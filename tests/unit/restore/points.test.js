// BACKUP-AC-38 / BACKUP-TC-76: a policy that records both a successful and a
// failed run keeps the failure in its run history and never offers it as a
// restore point; with no successful run the restore entry is unavailable and
// says why (BACKUP-C-4).
import assert from "node:assert/strict";
import { test } from "node:test";

import { ITEM_RUNS, buildPage } from "../../../assets/app/model.js";
import { renderWindow } from "../../../assets/app/render.js";
import {
  OBSERVED_AT,
  completedRunPolicy,
  mixedRunsPolicy,
  projectionOf,
} from "../fixtures/controlplane.js";
import { attributeIn, entryMarkup, itemMarkup, visibleText } from "../fixtures/display.js";

const AT_OBSERVATION = new Date(OBSERVED_AT);

function pageOf(policy) {
  return buildPage({ policies: [projectionOf(policy)], now: AT_OBSERVATION });
}

function restoreOptions(form) {
  return [...form.matchAll(/<option[^>]*value="([^"]*)"/g)].map((match) => match[1]);
}

test("成功与失败运行并存__失败运行留在运行历史但不列为恢复点", () => {
  const policy = mixedRunsPolicy();
  const [earlier, current, failed] = policy.status.runs;
  const page = pageOf(policy);
  const view = page.policies[0];

  assert.equal(policy.status.lastBackup.path, failed.path, "前置：当前结果是失败记录");
  assert.equal(view.items[ITEM_RUNS].state, "Failed", "失败结果仍是运行历史的当前状态");
  assert.equal(view.items[ITEM_RUNS].run.path, failed.path, "运行历史读到的是失败运行");
  assert.deepEqual(
    view.restoreRuns.map((run) => run.path),
    [earlier.path, current.path],
    "两条成功运行都是可恢复点",
  );

  const html = renderWindow(page);
  const form = entryMarkup(html, "restore");
  const options = restoreOptions(form);

  assert.deepEqual(options, [earlier.path, current.path], "恢复选择列出两条成功运行");
  assert.ok(!options.includes(failed.path), "失败运行不出现在恢复选择里");
  const select = form.match(/<select[^>]*name="run"[^>]*>/);
  assert.ok(select, "恢复表单有运行选择");
  const defaultRun = attributeIn(select[0], "data-default-run");
  assert.equal(defaultRun, current.path, "默认恢复点是当前成功运行");
  assert.notEqual(defaultRun, earlier.path, "默认恢复点不是较早的成功运行");
});

test("只有失败运行__恢复入口不可用并说明没有可恢复的运行", () => {
  const policy = completedRunPolicy();
  policy.status.lastBackup = {
    ...policy.status.lastBackup,
    succeeded: false,
    reason: "备份写入失败",
    diffs: [],
  };
  const page = pageOf(policy);
  const view = page.policies[0];

  assert.deepEqual(view.restoreRuns, [], "失败运行不构成恢复点");
  const entry = view.entries.find((item) => item.id === "restore");
  assert.equal(entry.available, false, "没有恢复点时入口不可用");
  assert.equal(entry.reason.code, "no-run");
  assert.match(entry.reason.message, /没有可恢复的运行/);

  const html = renderWindow(page);
  const form = entryMarkup(html, "restore");
  assert.equal(attributeIn(form, "data-available"), "false");
  assert.match(visibleText(form), /没有可恢复的运行/, "入口说明不可用的原因");
  const select = form.match(/<select[^>]*name="run"[^>]*>/);
  assert.ok(select && /\bdisabled\b/.test(select[0]), "没有恢复点时选择被禁用");
  assert.deepEqual(restoreOptions(form), [], "失败运行不成为选项");
  assert.match(visibleText(itemMarkup(html, ITEM_RUNS)), /失败/, "运行历史仍显示失败结果");
});
