// BACKUP-AC-38 / BACKUP-TC-76: the restore confirmation defaults to a new
// application and new volumes over the latest successful run; an explicit
// in-place choice shows the stop requirement, and while the source still runs
// the submission is blocked with a readable reason and no bypass (BACKUP-C-3,
// BACKUP-C-4, KOSD-C-41). The cases assert the window's request and the result
// projection it renders; the objects the controller creates are not claimed.
import assert from "node:assert/strict";
import { test } from "node:test";

import { submitRestoreEntry } from "../../../assets/app/actions.js";
import { createControlPlane } from "../../../assets/app/control.js";
import { buildPage } from "../../../assets/app/model.js";
import {
  renderEntryOutcome,
  renderRestoreEntry,
  renderWindow,
} from "../../../assets/app/render.js";
import {
  OBSERVED_AT,
  fakeControlPlane,
  mixedRunsPolicy,
  projectionOf,
  restoreJob,
} from "../fixtures/controlplane.js";
import {
  attributeIn,
  entryMarkup,
  formValues,
  restoreMarkup,
  visibleText,
} from "../fixtures/display.js";

const BASE = "https://console.apps.kos.tsic.top";
const AT_NOW = new Date(OBSERVED_AT);

function pageOf(policy) {
  return buildPage({ policies: [projectionOf(policy)], now: AT_NOW });
}

function restoreEntryOf(view) {
  return view.entries.find((item) => item.id === "restore");
}

test("恢复确认默认__新应用与新卷且不要求停机", () => {
  const policy = mixedRunsPolicy();
  const [earlier, current] = policy.status.runs;
  const page = pageOf(policy);
  const form = entryMarkup(renderWindow(page), "restore");
  const values = formValues(form);

  assert.equal(values.get("inPlace"), null, "原地恢复未被默认选中");
  assert.equal(values.get("run"), current.path, "默认恢复点是当前成功运行");
  assert.notEqual(values.get("run"), earlier.path, "默认恢复点不是较早的成功运行");
  assert.match(visibleText(form), /恢复到新实例/, "默认提交恢复到新实例");
  assert.match(visibleText(form), /新建应用/, "确认写明会新建应用");
  assert.match(visibleText(form), /新卷/, "确认写明会新建卷");
  assert.ok(!form.includes("data-stop-requirement"), "默认形态不要求停机");
});

test("按默认确认提交__请求使用最新成功运行且结果面呈现新实例投影", async () => {
  const policy = mixedRunsPolicy();
  const [earlier, current] = policy.status.runs;
  const control = fakeControlPlane({ policies: [policy] });
  const client = createControlPlane({ baseURL: BASE, fetchImpl: control.fetchImpl });
  const values = formValues(entryMarkup(renderWindow(pageOf(policy)), "restore"));

  const outcome = await submitRestoreEntry(client, {
    name: "media-restore",
    namespace: values.get("namespace"),
    policy: values.get("policy"),
    run: values.get("run"),
    targetApplication: "media-restored",
    inPlace: values.get("inPlace") === "on",
  });

  assert.equal(outcome.accepted, true, "默认形态的提交被接受");
  const [created] = control.state.created;
  assert.equal(created.spec.inPlace, false, "提交的是恢复到新实例");
  assert.equal(created.spec.run, current.path, "恢复读当前成功运行");
  assert.notEqual(created.spec.run, earlier.path, "恢复不读较早的成功运行");
  assert.notEqual(created.spec.run, policy.status.lastBackup.path, "恢复不读失败运行");

  const card = restoreMarkup(
    renderWindow(
      buildPage({
        policies: [projectionOf(policy)],
        restores: [projectionOf(restoreJob())],
        now: AT_NOW,
      }),
    ),
    "home/media-restore",
  );
  const text = visibleText(card);
  assert.ok(text.includes("media-restored"), "结果面呈现新应用");
  assert.ok(text.includes("media-restored-data"), "结果面呈现新卷");
  assert.ok(text.includes("media-data-pvc"), "源 PVC 保留");
});

test("显式原地且源仍运行__显示阻塞原因且不提供绕过", async () => {
  const policy = mixedRunsPolicy();
  const control = fakeControlPlane({ policies: [policy], appRunning: true });
  const client = createControlPlane({ baseURL: BASE, fetchImpl: control.fetchImpl });
  const view = pageOf(policy).policies[0];
  const declared = renderRestoreEntry(restoreEntryOf(view), view, { declared: true });

  assert.ok(declared.includes("data-stop-requirement"), "声明后入口显示停机要求");
  const values = formValues(declared);
  assert.equal(values.get("inPlace"), "on", "显式选择的是原地恢复");
  assert.equal((declared.match(/<button[^>]*data-action="restore"/g) ?? []).length, 1, "只有一个提交入口");
  assert.ok(!/绕过|强制|data-force|data-bypass/.test(declared), "入口不给绕过或强制选项");

  const outcome = await submitRestoreEntry(client, {
    name: "media-inplace",
    namespace: values.get("namespace"),
    policy: values.get("policy"),
    run: values.get("run"),
    targetApplication: "media",
    inPlace: true,
  });

  assert.equal(outcome.accepted, false, "源运行中提交被阻塞");
  assert.equal(outcome.reason.code, "application-running");
  assert.match(outcome.reason.message, /未停机/, "原因指向应用未停机");
  const shown = renderEntryOutcome(outcome);
  assert.equal(attributeIn(shown, "data-accepted"), "false");
  assert.equal(attributeIn(shown, "data-code"), "application-running");
  assert.match(visibleText(shown), /未停机/, "阻塞原因在同页可读");

  assert.deepEqual(
    control.requests.map((request) => [request.method, request.path]),
    [["POST", "/api/v1/resources/RestoreJob"]],
    "拒绝路径只发一次提交，不重试也不改走其他入口",
  );
  assert.equal(control.state.created.length, 0, "阻塞时不产生恢复作业");
});
