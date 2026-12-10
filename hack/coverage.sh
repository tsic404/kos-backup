#!/usr/bin/env bash
# Coverage collection and gating for kos-backup.
#
# Both languages use one collection entry and one counting formula so a before
# and an after measurement are comparable:
#   - Go: statement counts from the coverprofile (raw, not the rounded
#     `go tool cover -func` percentage), reported per source file. Only the
#     packages that ship production code are measured; tests/integration needs
#     the install path and is kept as contract evidence outside the denominator.
#   - Node: line counts from the lcov report, reported per source file. The
#     suite runs with `--test-coverage-include-all`, so a production module the
#     tests never load appears with the tool's own 0/N record instead of being
#     dropped from the denominator. The report must hold exactly one well-formed
#     record for every file in `assets/**/*.js`: a missing, duplicate, malformed
#     or foreign record fails the gate rather than shrinking the denominator.
#     No source line count is ever entered by hand.
#
# Node 26.7 or newer is required for `--test-coverage-include-all`; the check
# refuses an older interpreter instead of falling back to a smaller report.
#
# Usage: hack/coverage.sh go|node|node-check <lcov>
#   node-check checks and counts an existing lcov report, which is how the
#   exact-source guard and the threshold can be exercised in both directions.
# Env:
#   COVERAGE_DIR              report directory (default dist/coverage)
#   COVERAGE_MIN              minimum percentage (default 80)
#   GO_RUN                    -run pattern for the Go unit tests (default .)
#   NODE_TEST_FILES           explicit test files (default: git ls-files tests/unit/**)
#   NODE_NAME_PATTERN         --test-name-pattern for a selected subset
set -u

root=$(git rev-parse --show-toplevel) || exit 1
cd "$root" || exit 1
out=${COVERAGE_DIR:-dist/coverage}
mkdir -p "$out"
min=${COVERAGE_MIN:-80}
go=${GO:-go}
node=${JS:-node}

# check_node_lcov validates one lcov report against the production source set,
# then counts its raw LH/LF lines. Every source needs exactly one record with a
# non-empty path, a positive integer LF and an LH within 0..LF; a counter line
# outside a record, an empty SF, a duplicate counter or a record outside the set
# fails the gate.
check_node_lcov() {
  report=$1
  expected=$(mktemp)
  parsed=$(mktemp)
  records=$(mktemp)
  actual=$(mktemp)
  duplicate=$(mktemp)
  missing=$(mktemp)
  unexpected=$(mktemp)
  trap 'rm -f "$expected" "$parsed" "$records" "$actual" "$duplicate" "$missing" "$unexpected"' EXIT

  git ls-files --cached --others --exclude-standard -- ':(glob)assets/**/*.js' | sort >"$expected"

  awk '
    function fail(message) { printf "ERR\t%s\n", message }
    function reset() { in_record = 0; sf = ""; lh = ""; lf = ""; seen_lh = 0; seen_lf = 0 }
    function close_record() {
      in_record = 0
      if (sf == "") { fail("empty SF record"); return }
      if (!seen_lh || !seen_lf) { printf "ERR\t%s\tmissing LH or LF\n", sf; return }
      if (lf !~ /^[0-9]+$/ || lf + 0 <= 0) { printf "ERR\t%s\tLF is not a positive integer (%s)\n", sf, lf; return }
      if (lh !~ /^[0-9]+$/ || lh + 0 > lf + 0) { printf "ERR\t%s\tLH is outside 0..LF (%s)\n", sf, lh; return }
      printf "REC\t%s\t%d\t%d\n", sf, lh + 0, lf + 0
    }
    /^SF:/ {
      if (in_record) { printf "ERR\t%s\tsource record not ended before the next SF\n", sf }
      reset()
      in_record = 1
      sf = substr($0, 4)
      next
    }
    /^LH:/ {
      if (!in_record) { fail("LH outside a source record"); next }
      if (seen_lh) { printf "ERR\t%s\tduplicate LH\n", sf; next }
      lh = substr($0, 4); seen_lh = 1; next
    }
    /^LF:/ {
      if (!in_record) { fail("LF outside a source record"); next }
      if (seen_lf) { printf "ERR\t%s\tduplicate LF\n", sf; next }
      lf = substr($0, 4); seen_lf = 1; next
    }
    /^end_of_record$/ {
      if (!in_record) { fail("end_of_record outside a source record"); next }
      close_record(); next
    }
    /^end_of_record/ { fail("malformed end_of_record: " $0); next }
    END { if (in_record) printf "ERR\t%s\tsource record not ended at EOF\n", sf }
  ' "$report" >"$parsed"

  if grep -q '^ERR' "$parsed"; then
    echo "node coverage: the report is not valid:" >&2
    sed -n 's/^ERR\t//p' "$parsed" | sed 's/^/  /' >&2
    exit 1
  fi

  grep '^REC' "$parsed" >"$records"
  cut -f2 "$records" | sort >"$actual"
  cut -f2 "$records" | sort | uniq -d >"$duplicate"
  if [ -s "$duplicate" ]; then
    echo "node coverage: duplicate source records:" >&2
    sed 's/^/  /' "$duplicate" >&2
    exit 1
  fi

  comm -23 "$expected" "$actual" >"$missing"
  comm -13 "$expected" "$actual" >"$unexpected"
  if [ -s "$missing" ]; then
    echo "node coverage: the report has no record for these production sources:" >&2
    sed 's/^/  /' "$missing" >&2
    exit 1
  fi
  if [ -s "$unexpected" ]; then
    echo "node coverage: the report carries sources outside the production set:" >&2
    sed 's/^/  /' "$unexpected" >&2
    exit 1
  fi

  awk -F'\t' -v min="$min" '
    /^REC/ { printf "  %-45s %5d/%-5d\n", $2, $3, $4; lh += $3; lf += $4 }
    END {
      printf "node lines: %d/%d (%.2f%%), gate %d%%\n", lh, lf, (lf ? 100 * lh / lf : 0), min
      exit !(lf > 0 && lh * 100 >= min * lf)
    }' "$records"
}

case ${1:-} in
go)
  # Only the unit-test packages: `./...` would also run the
  # integration suite and report it as unit coverage.
  "$go" test . ./cmd/... -count=1 -covermode=count -run "${GO_RUN:-.}" \
    -coverprofile="$out/go.out" || exit $?
  awk 'NR > 1 {
      split($1, where, ":")
      file = where[1]
      total[file] += $2
      if ($3 + 0 > 0) seen[file] += $2
    }
    END {
      for (file in total) printf "  %-60s %5d/%-5d\n", file, seen[file] + 0, total[file]
    }' "$out/go.out" | sort
  awk -v min="$min" 'NR > 1 {total += $2; if ($3 + 0 > 0) hit += $2}
    END {
      printf "go statements: %d/%d (%.2f%%), gate %d%%\n", hit, total, (total ? 100 * hit / total : 0), min
      exit !(total > 0 && hit * 100 >= min * total)
    }' "$out/go.out"
  ;;
node)
  if ! "$node" --help 2>&1 | grep -q -- '--test-coverage-include-all'; then
    echo "node coverage: $("$node" --version 2>/dev/null) lacks --test-coverage-include-all; use Node 26.7 or newer" >&2
    exit 1
  fi
  if [ -n "${NODE_TEST_FILES:-}" ]; then
    # shellcheck disable=SC2206
    files=(${NODE_TEST_FILES})
  else
    mapfile -t files < <(git ls-files --cached --others --exclude-standard -- ':(glob)tests/unit/**/*.test.js')
  fi
  if [ ${#files[@]} -eq 0 ]; then
    echo "node coverage: no test files selected" >&2
    exit 1
  fi
  args=(--test --experimental-test-coverage --test-coverage-include-all
    --test-coverage-include='assets/**'
    --test-reporter=spec --test-reporter-destination=stdout
    --test-reporter=lcov --test-reporter-destination="$out/node.lcov")
  if [ -n "${NODE_NAME_PATTERN:-}" ]; then
    args+=("--test-name-pattern=$NODE_NAME_PATTERN")
  fi
  "$node" "${args[@]}" "${files[@]}" || exit $?
  check_node_lcov "$out/node.lcov"
  ;;
node-check)
  [ -n "${2:-}" ] || { echo "usage: hack/coverage.sh node-check <lcov>" >&2; exit 2; }
  check_node_lcov "$2"
  ;;
*)
  echo "usage: hack/coverage.sh go|node|node-check <lcov>" >&2
  exit 2
  ;;
esac
