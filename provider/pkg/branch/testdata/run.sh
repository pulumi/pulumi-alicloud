#!/usr/bin/env bash
set -euo pipefail
export PULUMI_HOME="$HOME/.pulumi" PULUMI_SKIP_UPDATE_CHECK=true
export PULUMI_DISABLE_AUTOMATIC_PLUGIN_ACQUISITION=true PULUMI_CONFIG_PASSPHRASE=preview-only
mkdir -p "$PULUMI_HOME/backend"
node server.cjs "$PULUMI_HOME/port" > "$PULUMI_HOME/sql.log" &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; wait "$pid" || true; cat "$PULUMI_HOME/sql.log"' EXIT
for i in {1..50}; do test -s "$PULUMI_HOME/port" && break; sleep 0.1; done
port=$(cat "$PULUMI_HOME/port")
pulumi login "file://$PULUMI_HOME/backend"
pulumi stack init trial
pulumi config set endpoint "127.0.0.1:$port"
pulumi config set --secret password test-local-only
pulumi preview --color never --non-interactive
test ! -s "$PULUMI_HOME/sql.log"
pulumi up --yes --skip-preview --color never --non-interactive
test "$(pulumi stack output status)" = RUNNING
test "$(pulumi stack output database)" = ci_1234
pulumi stack export > "$PULUMI_HOME/state.json"
if grep -q test-local-only "$PULUMI_HOME/state.json"; then exit 1; fi
grep -q 'alicloud:drds/polardbxBranch:PolardbxBranch' "$PULUMI_HOME/state.json"
pulumi refresh --yes --skip-preview --color never --non-interactive
pulumi preview --expect-no-changes --non-interactive --color never
pulumi destroy --yes --skip-preview --non-interactive --color never
test "$(grep -c '^CREATE BRANCH' "$PULUMI_HOME/sql.log")" = 1
test "$(grep -c '^SHOW BRANCHES' "$PULUMI_HOME/sql.log")" -ge 2
test "$(grep -c '^DROP BRANCH' "$PULUMI_HOME/sql.log")" = 1

cp preview.ts index.ts
pulumi stack init combined
pulumi preview --color never --non-interactive | tee cloud.log
grep -q 'alicloud:drds:PolardbxInstance' cloud.log
if grep -q 'PolardbxBranch' cloud.log; then exit 1; fi
MIXED=true pulumi preview --color never --non-interactive | tee both.log
grep -q 'alicloud:drds:PolardbxInstance' both.log
grep -q 'alicloud:drds:PolardbxBranch' both.log
