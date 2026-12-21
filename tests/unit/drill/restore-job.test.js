// KOSD-C-83 / BACKUP-C-4: an on-demand drill travels as a RestoreJob, but the
// page keeps its conclusion on the policy's drill item and lists only actual
// restores in the restore results.
import assert from "node:assert/strict";
import { test } from "node:test";

import { ITEM_DRILL, buildPage } from "../../../assets/app/model.js";
import { OBSERVED_AT, completedRunPolicy, projectionOf, restoreJob } from "../fixtures/controlplane.js";

const AT_OBSERVATION = new Date(OBSERVED_AT);

test("演练 RestoreJob 不进入恢复结果，策略演练项仍显示结论", () => {
  const policy = completedRunPolicy();
  const drillJob = restoreJob({ name: "drill-abc" });
  drillJob.spec.drill = true;
  const restore = restoreJob({ name: "media-restore" });

  const page = buildPage({
    policies: [projectionOf(policy)],
    restores: [projectionOf(drillJob), projectionOf(restore)],
    now: AT_OBSERVATION,
  });

  assert.deepEqual(
    page.restores.map((item) => item.name),
    ["media-restore"],
    "恢复结果只列实际恢复作业",
  );
  assert.equal(page.policies[0].items[ITEM_DRILL].state, policy.status.lastDrill.phase);
  assert.equal(page.policies[0].items[ITEM_DRILL].drill.run, policy.status.lastDrill.run);
});
