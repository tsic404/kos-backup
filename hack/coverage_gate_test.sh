#!/usr/bin/env bash
# Cases for the lcov validation in hack/coverage.sh: one complete, well-formed
# report passes and every malformed or incomplete report fails with a readable
# diagnosis. The script calls the same `node-check` entry the collection uses,
# so a gate change that starts accepting a broken report fails these cases.
#
# Case names follow `<场景>__<可观察预期结果>`; each rejection asserts both the
# nonzero exit and the diagnosis the gate prints.
set -u

root=$(git rev-parse --show-toplevel) || exit 1
cd "$root" || exit 1
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gate=${GATE:-hack/coverage.sh}
failures=0

sources() {
  git ls-files --cached --others --exclude-standard -- ':(glob)assets/**/*.js' | sort
}

# valid writes one well-formed record per production source.
valid="$tmp/valid.lcov"
: >"$valid"
while read -r source; do
  printf 'SF:%s\nLH:1\nLF:2\nend_of_record\n' "$source" >>"$valid"
done < <(sources)
source_count=$(sources | wc -l | tr -d ' ')

expect_ok() { # file, case name
  if ! COVERAGE_MIN=0 bash "$gate" node-check "$1" >"$tmp/out" 2>&1; then
    echo "FAIL: $2 was refused" >&2
    sed 's/^/  /' "$tmp/out" >&2
    failures=$((failures + 1))
  elif ! grep -Fq "node lines: ${source_count}/$((source_count * 2))" "$tmp/out"; then
    echo "FAIL: $2 passed without the full denominator" >&2
    sed 's/^/  /' "$tmp/out" >&2
    failures=$((failures + 1))
  else
    echo "ok: $2"
  fi
}

expect_fail() { # file, case name, expected diagnosis
  if COVERAGE_MIN=0 bash "$gate" node-check "$1" >"$tmp/out" 2>&1; then
    echo "FAIL: $2 was accepted" >&2
    failures=$((failures + 1))
  elif ! grep -Fq "$3" "$tmp/out"; then
    echo "FAIL: $2 failed without the expected diagnosis ($3)" >&2
    sed 's/^/  /' "$tmp/out" >&2
    failures=$((failures + 1))
  else
    echo "ok: $2"
  fi
}

first_record="$tmp/first.lcov"
awk 'BEGIN {open = 0} /^SF:/ {open = 1} open {print} open && /^end_of_record$/ {exit}' "$valid" >"$first_record"

expect_ok "$valid" "完整有效报告__通过并按完整分母计数"

# Every case starts from the complete report, so a pass would mean the invalid
# additions were ignored rather than that a required source was missing.
{ cat "$valid"; printf 'SF:\nLH:1\nLF:1\nend_of_record\n'; } >"$tmp/empty-sf.lcov"
expect_fail "$tmp/empty-sf.lcov" "空SF记录__被拒绝并给出空SF诊断" "empty SF record"

{ printf 'LH:1\n'; cat "$valid"; } >"$tmp/stray-lh.lcov"
expect_fail "$tmp/stray-lh.lcov" "源记录外的LH__被拒绝并给出记录外诊断" "LH outside a source record"

{ cat "$valid"; printf 'LF:1\n'; } >"$tmp/stray-lf.lcov"
expect_fail "$tmp/stray-lf.lcov" "源记录外的LF__被拒绝并给出记录外诊断" "LF outside a source record"

awk 'BEGIN {open = 1} /^LF:/ && open {open = 0; next} {print}' "$valid" >"$tmp/missing-lf.lcov"
expect_fail "$tmp/missing-lf.lcov" "记录缺LF__被拒绝并给出缺计数诊断" "missing LH or LF"

{ cat "$valid"; cat "$first_record"; } >"$tmp/duplicate.lcov"
expect_fail "$tmp/duplicate.lcov" "重复源记录__被拒绝并给出重复诊断" "duplicate source records"

{ cat "$valid"; printf 'SF:hack/other.js\nLH:0\nLF:1\nend_of_record\n'; } >"$tmp/foreign.lcov"
expect_fail "$tmp/foreign.lcov" "清单外源记录__被拒绝并给出清单外诊断" "outside the production set"

awk 'BEGIN {skip = 0} /^SF:/ {skip = 1} skip && /^end_of_record$/ {skip = 0; next} !skip {print}' "$valid" >"$tmp/missing-source.lcov"
expect_fail "$tmp/missing-source.lcov" "缺少生产源记录__被拒绝并给出缺源诊断" "has no record for these production sources"

awk 'BEGIN {seen = 0} /^LH:/ && !seen {seen = 1; print "LH:3"; next} {print}' "$valid" >"$tmp/lh-above-lf.lcov"
expect_fail "$tmp/lh-above-lf.lcov" "LH大于LF__被拒绝并给出范围诊断" "LH is outside 0..LF"

awk 'BEGIN {seen = 0} /^LF:/ && !seen {seen = 1; print "LF:0"; next} {print}' "$valid" >"$tmp/zero-lf.lcov"
expect_fail "$tmp/zero-lf.lcov" "LF为零__被拒绝并给出非正整数诊断" "LF is not a positive"

awk 'BEGIN {dropped = 0} /^end_of_record$/ && !dropped {dropped = 1; next} {print}' "$valid" >"$tmp/not-ended-before-sf.lcov"
expect_fail "$tmp/not-ended-before-sf.lcov" "记录未结束即遇新SF__被拒绝并给出未结束诊断" "not ended before the next SF"

sed '$d' "$valid" >"$tmp/not-ended-at-eof.lcov"
expect_fail "$tmp/not-ended-at-eof.lcov" "EOF时记录未结束__被拒绝并给出未结束诊断" "not ended at EOF"

awk 'BEGIN {done = 0} /^end_of_record$/ && !done {done = 1; print "end_of_recordX"; next} {print}' "$valid" >"$tmp/malformed-end.lcov"
expect_fail "$tmp/malformed-end.lcov" "结束标记拼写异常__被拒绝并给出结束标记诊断" "malformed end_of_record"

if [ "$failures" -ne 0 ]; then
  echo "coverage gate cases: $failures failure(s)" >&2
  exit 1
fi
echo "coverage gate cases: all passed"
