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

set -euo pipefail

cd $(dirname $0)/../..
source hack/lib.sh

export PATH=$PATH:$(go env GOPATH)/bin

EXIT_CODE=0
SUMMARY=

echodate "Installing tools..."

# The installs run in parallel and each one is waited for by PID. A bare
# `wait` returns 0 no matter how its jobs exited, so a failed install only
# surfaced later as "command not found" in whichever check needed the tool.
install_names=()
install_pids=()

# Record the background job that was started just before this call.
track() {
  install_names+=("$1")
  install_pids+=($!)
}

apt-get update -qq && apt-get install -y -qq yamllint > /dev/null 2>&1 &
track apt-packages
curl -fsSL https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-4 | DESIRED_VERSION=v4.2.3 bash > /dev/null 2>&1 &
track helm
curl -fsSL -o /usr/local/bin/yq https://github.com/mikefarah/yq/releases/download/v4.53.3/yq_linux_amd64 && chmod +x /usr/local/bin/yq &
track yq
go install mvdan.cc/sh/v3/cmd/shfmt@v3.13.1 &
track shfmt
go install go.xrstf.de/gimps@v0.6.2 &
track gimps
go install github.com/kubermatic-labs/boilerplate@v0.3.0 &
track boilerplate
go install github.com/frapposelli/wwhrd@v0.4.0 &
track wwhrd

failed=()
for i in "${!install_pids[@]}"; do
  wait "${install_pids[$i]}" || failed+=("${install_names[$i]}")
done
if [[ ${#failed[@]} -gt 0 ]]; then
  echodate "ERROR: failed to install: ${failed[*]}"
  exit 1
fi

echodate "Tools installed."

try() {
  local title="$1"
  shift

  echodate "=== $title ==="
  echo

  start_time=$(date +%s)

  set +e
  "$@"
  exitCode=$?
  set -e

  elapsed_time=$(($(date +%s) - $start_time))
  TEST_NAME="$title" write_junit $exitCode "$elapsed_time"

  local status
  if [[ $exitCode -eq 0 ]]; then
    echo -e "\n[${elapsed_time}s] PASS"
    status=PASS
  else
    echo -e "\n[${elapsed_time}s] FAIL"
    status=FAIL
    EXIT_CODE=1
  fi

  SUMMARY="$SUMMARY\n$(printf "%-40s %s" "$title" "$status")"

  git reset --hard --quiet
  git clean --force

  echo
}

try "Verify Helm lock" ./hack/verify-helm-lock.sh
try "Verify addons patches" make verify-addons-patches
try "Verify go.mod" make check-dependencies
try "Verify YAML" yamllint -c .yamllint.conf .
try "Verify boilerplate" make verify-boilerplate
try "Verify imports" make verify-imports
try "Verify e2e loop budgets" make verify-e2e-loop-budgets
try "Verify shfmt" shfmt -l -sr -i 2 -d hack
try "Verify licenses" ./hack/verify-licenses.sh

echo
echo "SUMMARY"
echo "======="
echo
echo "Check                                    Result"
echo "-----------------------------------------------"
echo -e "$SUMMARY"

exit $EXIT_CODE
