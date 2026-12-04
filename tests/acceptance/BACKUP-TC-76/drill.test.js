// BACKUP-AC-38 / BACKUP-TC-76: a drill targets the policy's most recent
// successful run and the entry lets nobody name an older restore point
// (KOSD-C-83, BACKUP-C-4). A drill that finds a check unequal stays failed and
// lists every difference (KOSD-C-42).
import assert from "node:assert/strict";
import { test } from "node:test";

import { submitDrill } from "../../../assets/app/actions.js";
import { createControlPlane } from "../../../assets/app/control.js";
import { ITEM_DRILL, buildPage } from "../../../assets/app/model.js";
import { renderWindow } from "../../../assets/app/render.js";
import {
  OBSERVED_AT,
  failedDrillPolicy,
  fakeControlPlane,
  mixedRunsPolicy,
  projectionOf,
} from "../fixtures/controlplane.js";
import { attributeIn, entryMarkup, itemMarkup, visibleText } from "../fixtures/display.js";

const BASE = "https://console.apps.kos.tsic.top";
const AT_OBSERVATION = new Date(OBSERVED_AT);

function pageOf(policy) {
  return buildPage({ policies: [projectionOf(policy)], now: AT_OBSERVATION });
}

test("较新的失败运行与较早的成功运行__演练目标是最近成功运行", () => {
  const policy = mixedRunsPolicy();
  const [earlier, current, failed] = policy.status.runs;
  const page = pageOf(policy);
  const view = page.policies[0];

  assert.equal(view.drillTarget.path, current.path, "演练目标是当前成功运行");
  assert.notEqual(view.drillTarget.path, earlier.path, "演练目标不是较早的成功运行");
  assert.notEqual(view.drillTarget.path, failed.path, "失败运行不是演练目标");

  const form = entryMarkup(renderWindow(page), "drill");
  assert.equal(attributeIn(form, "data-drill-target"), current.path, "入口标出演练将使用的运行");
  assert.ok(visibleText(form).includes(current.path), "所用运行可读");
  assert.ok(!visibleText(form).includes(earlier.path), "较早的成功运行不可被点名");
  assert.ok(!visibleText(form).includes(failed.path), "失败运行不能成为演练目标");
  assert.ok(!form.includes('name="run"'), "入口不让用户点名旧恢复点");
});
test("演练校验不一致__差异项逐条可读且演练判失败", () => {
  const policy = failedDrillPolicy();
  const page = pageOf(policy);
  const item = itemMarkup(renderWindow(page), ITEM_DRILL);

  assert.equal(attributeIn(item, "data-state"), "Failed", "演练失败不呈现为成功");
  const rows = [...item.matchAll(/data-diff-item="([^"]+)"/g)].map((match) => match[1]);
  assert.deepEqual(rows, ["files"], "差异项按项列出");
  assert.match(visibleText(item), /41→42|41.*42/, "基线与观测值可读");
  assert.ok(item.includes('data-diff-source="KOSD-C-42"'), "差异项标为 KOSD-C-42 计算源");
});

test("演练提交__请求只标识策略与动作，不携带目标运行", async () => {
  const policy = mixedRunsPolicy();
  const control = fakeControlPlane({ policies: [policy] });
  const client = createControlPlane({ baseURL: BASE, fetchImpl: control.fetchImpl });

  await submitDrill(client, {
    namespace: policy.metadata.namespace,
    name: policy.metadata.name,
  });

  assert.equal(control.requests.length, 1, "提交只发一个动作请求");
  const [request] = control.requests;
  assert.deepEqual(request.body, {
    kind: "BackupPolicy",
    namespace: "home",
    name: "nightly",
    action: "drill",
  });
  assert.equal(Object.hasOwn(request.body, "run"), false, "目标运行由控制面取最近成功运行");
});
