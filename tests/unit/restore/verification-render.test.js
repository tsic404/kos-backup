// BACKUP-AC-34 / BACKUP-TC-69, display layer: the four items the restore is
// judged by — table row counts, file count, total bytes and content checksum —
// are readable for both the baseline and the observed values, each column from
// its own side of the projection, and a mismatch is rendered as a failure with
// one difference row per item and per-column values.
import assert from "node:assert/strict";
import { test } from "node:test";

import { buildPage } from "../../../assets/app/model.js";
import { renderWindow } from "../../../assets/app/render.js";
import {
  OBSERVED_AT,
  projectionOf,
  restoreJob,
  restoreMetrics,
} from "../fixtures/controlplane.js";
import { attributeIn, metricsMarkup, restoreMarkup, visibleText } from "../fixtures/display.js";

const AT_OBSERVATION = new Date(OBSERVED_AT);

function render(job) {
  return renderWindow(
    buildPage({ policies: [], restores: [projectionOf(job)], now: AT_OBSERVATION }),
  );
}

/** distinctJob gives every baseline value a different observed value. */
function distinctJob() {
  return restoreJob({
    observed: restoreMetrics({
      tables: [
        { name: "orders", rows: 119 },
        { name: "lines", rows: 399 },
      ],
      files: 42,
      bytes: 1048577,
      checksum: "sha256:beef",
    }),
  });
}

/** diffRows reads the rendered difference table row by row, cells included. */
function diffRows(card) {
  return [...String(card).matchAll(/<tr data-diff-item="([^"]*)">([\s\S]*?)<\/tr>/g)].map(
    ([, item, cells]) => ({
      item,
      cells: [...cells.matchAll(/<td>([^<]*)<\/td>/g)].map((match) => match[1]),
    }),
  );
}

/** assertSide checks one metrics block against the side it must render. */
function assertSide(card, side, expected) {
  const block = metricsMarkup(card, side);
  assert.ok(block, `${side} 可读`);
  assert.equal(attributeIn(block, "data-files"), String(expected.files), `${side} 文件数`);
  assert.equal(attributeIn(block, "data-bytes"), String(expected.bytes), `${side} 总字节数`);
  assert.equal(attributeIn(block, "data-checksum"), expected.checksum, `${side} 内容校验和`);
  assert.equal(
    attributeIn(block, "data-tables"),
    expected.tables.map((table) => `${table.name}=${table.rows}`).join("，"),
    `${side} 每张表的行数`,
  );
  const text = visibleText(block);
  for (const label of ["文件数", "总字节数", "校验和", "表行数"]) {
    assert.ok(text.includes(label), `${side} 缺少「${label}」`);
  }
}

test("两栏取值不同__基线与观测值各按本栏渲染", () => {
  const job = distinctJob();
  const card = restoreMarkup(render(job), "home/media-restore");

  assertSide(card, "baseline", {
    tables: [
      { name: "orders", rows: 120 },
      { name: "lines", rows: 400 },
    ],
    files: 41,
    bytes: 1048576,
    checksum: "sha256:2f9c",
  });
  assertSide(card, "observed", {
    tables: [
      { name: "orders", rows: 119 },
      { name: "lines", rows: 399 },
    ],
    files: 42,
    bytes: 1048577,
    checksum: "sha256:beef",
  });

  const baseline = metricsMarkup(card, "baseline");
  const observed = metricsMarkup(card, "observed");
  for (const attribute of ["data-files", "data-bytes", "data-checksum", "data-tables"]) {
    assert.notEqual(
      attributeIn(observed, attribute),
      attributeIn(baseline, attribute),
      `观测栏的 ${attribute} 不是基线栏的副本`,
    );
  }
});

test("四项各不相同__差异行逐项带本栏数值", () => {
  const card = restoreMarkup(render(distinctJob()), "home/media-restore");

  assert.equal(attributeIn(card, "data-verdict"), "Failed");
  assert.match(visibleText(card), /失败/, "判定为失败");

  assert.deepEqual(diffRows(card), [
    { item: "bytes", cells: ["bytes", "1048576", "1048577"] },
    { item: "checksum", cells: ["checksum", "sha256:2f9c", "sha256:beef"] },
    { item: "files", cells: ["files", "41", "42"] },
    { item: "tables.lines", cells: ["tables.lines", "400", "399"] },
    { item: "tables.orders", cells: ["tables.orders", "120", "119"] },
  ]);
});

test("仅文件数不一致__只列文件数差异且两栏其余相同", () => {
  const job = restoreJob();
  job.status.observed.files = 42;
  const card = restoreMarkup(render(job), "home/media-restore");

  assert.equal(attributeIn(card, "data-verdict"), "Failed");
  assert.deepEqual(diffRows(card), [{ item: "files", cells: ["files", "41", "42"] }]);
  assert.equal(attributeIn(metricsMarkup(card, "baseline"), "data-files"), "41");
  assert.equal(attributeIn(metricsMarkup(card, "observed"), "data-files"), "42");
  assert.equal(
    attributeIn(metricsMarkup(card, "baseline"), "data-bytes"),
    attributeIn(metricsMarkup(card, "observed"), "data-bytes"),
    "未变化的字节数两栏相同",
  );
});

test("阶段进行中__不呈现成功", () => {
  const job = restoreJob({ phase: "Verifying" });
  const card = restoreMarkup(render(job), "home/media-restore");

  assert.equal(attributeIn(card, "data-phase"), "Verifying", "阶段等于恢复作业的状态");
  assert.equal(attributeIn(card, "data-verdict"), "Pending");
  assert.ok(!visibleText(card).includes("成功"), "校验未完成时不呈现成功");
});
