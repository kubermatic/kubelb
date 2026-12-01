#!/usr/bin/env bash

# Copyright 2026 The KubeLB Authors.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# A chainsaw retry loop whose sleep budget exceeds its step timeout is killed
# mid-wait: the test fails without ever printing the loop's own failure
# message or diagnostics, and slow-but-converging waits die early (this is
# how backend-transport-switch and the Aug 2026 airgap flakes bit us).
#
# Two heuristics per script operation (from one `timeout: Ns` line to the next):
#
# 1. max(seq 1 N) * max(sleep S) must not exceed the timeout. Command overhead
#    (kubectl, curl --max-time) is deliberately ignored, so equality passes;
#    only loops that cannot finish even with instant commands are flagged.
#
# 2. A `--timeout=T` wait (kubectl wait, kubectl rollout status) inside a
#    `seq 1 N` loop blocks for the full T on every iteration in which the
#    condition is not met yet, which in a retry loop is the normal case. So
#    N * (max sleep in that loop + sum of such waits in that loop) must not
#    exceed the timeout either. Only waits whose failure keeps the loop going
#    are counted: used as an `if`/`while`/`until` condition, or followed by
#    `||`. A wait whose failure ends a `set -e` script runs at most once.
#    This is how manager-metrics died on 18 Nov 2026: 10 x (30s wait + 3s
#    sleep) inside a 180s step, killed on attempt 6 without a message.

set -euo pipefail

cd "$(dirname "$0")/.."
source hack/lib.sh

FAILED=0

while IFS= read -r file; do
  violations=$(awk '
    function flush() {
      if (t > 0 && n > 0 && s > 0 && n * s > t) {
        printf "  line %d: timeout=%ds but loop sleeps up to %dx%ds=%ds\n", tline, t, n, s, n * s
      }
      n = 0
      s = 0
      depth = 0
      errexit = 0
    }
    # Close the innermost loop and check heuristic 2 for it.
    function close_loop(    budget) {
      if (depth < 1) return
      if (t > 0 && ln[depth] > 0 && lw[depth] > 0) {
        budget = ln[depth] * (ls[depth] + lw[depth])
        if (budget > t) {
          printf "  line %d: timeout=%ds but loop waits up to %dx(%ds sleep + %ds --timeout)=%ds\n", lstart[depth], t, ln[depth], ls[depth], lw[depth], budget
        }
      }
      depth--
    }
    # Join backslash continuations so a command is judged as one line.
    {
      if (pending != "") {
        $0 = pending " " $0
        pending = ""
      }
      if ($0 ~ /\\[ \t]*$/) {
        sub(/\\[ \t]*$/, "")
        pending = $0
        next
      }
    }
    match($0, /timeout:[ ]*[0-9]+s/) {
      flush()
      t = substr($0, RSTART, RLENGTH)
      gsub(/[^0-9]/, "", t)
      t += 0
      tline = NR
      next
    }
    /^[ \t]*set -[a-z]*e/ { errexit = 1 }
    /^[ \t]*(for|while|until)[ \t].*;[ \t]*do[ \t]*$/ {
      depth++
      ln[depth] = 0
      ls[depth] = 0
      lw[depth] = 0
      lstart[depth] = NR
      if (match($0, /seq 1 [0-9]+/)) ln[depth] = substr($0, RSTART + 6, RLENGTH - 6) + 0
    }
    match($0, /seq 1 [0-9]+/) {
      v = substr($0, RSTART + 6, RLENGTH - 6) + 0
      if (v > n) n = v
    }
    match($0, /sleep [0-9]+/) {
      v = substr($0, RSTART + 6, RLENGTH - 6) + 0
      if (v > s) s = v
      if (depth > 0 && v > ls[depth]) ls[depth] = v
    }
    depth > 0 && match($0, /--timeout[= ][0-9]+[sm]/) {
      tolerated = !errexit || $0 ~ /^[ \t]*(if|elif|while|until)[ \t]/ || $0 ~ /\|\|/
      if (tolerated) {
        v = substr($0, RSTART + 10, RLENGTH - 11) + 0
        if (substr($0, RSTART + RLENGTH - 1, 1) == "m") v *= 60
        lw[depth] += v
      }
    }
    /^[ \t]*done[ \t]*$/ || /^[ \t]*done[ \t;|&<>)]/ { close_loop() }
    END { flush() }
  ' "$file")
  if [[ -n "$violations" ]]; then
    echodate "FAIL: ${file}"
    echo "$violations"
    FAILED=1
  fi
done < <(find test/e2e/tests test/e2e/step-templates -name '*.yaml')

if [[ $FAILED -ne 0 ]]; then
  echodate "Loop budgets above exceed their step timeout. Either raise the"
  echodate "step timeout past the loop's worst case or shrink the loop; see"
  echodate "the pitfalls section in test/e2e/AGENTS.md."
  exit 1
fi

echodate "All e2e retry-loop budgets fit inside their step timeouts."
