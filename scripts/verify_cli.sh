#!/usr/bin/env bash
set -u

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP="$(mktemp -d /tmp/bookkeeping-verify.XXXXXX)"
LOG="$PROJECT_ROOT/verification/commands.log"
mkdir -p "$PROJECT_ROOT/verification"
: > "$LOG"

cleanup() {
  find "$TMP" -mindepth 1 -delete 2>/dev/null || true
  rmdir "$TMP" 2>/dev/null || true
}
trap cleanup EXIT

run_cli() {
  local label="$1"
  shift
  printf '\n### %s\n$ bookkeeping %s\n' "$label" "$*" >> "$LOG"
  docker run --rm \
    --user "$(id -u):$(id -g)" \
    -v "$TMP:/data" \
    -e BOOKKEEPING_DATA=/data/ledger.json \
    bookkeeping-cli:verify "$@" > "$TMP/out.txt" 2>&1
  local status=$?
  cat "$TMP/out.txt" >> "$LOG"
  cat "$TMP/out.txt"
  printf 'exit=%s\n' "$status" >> "$LOG"
  return "$status"
}

set +e

run_cli "根命令帮助" --help
run_cli "add 子命令帮助" add --help
run_cli "非法金额校验" add --amount 0 --category 餐饮 --date 2026-08-16 --note "非法零金额"
run_cli "非法日期校验" add --amount 10.00 --category 餐饮 --date 2026-02-30 --note "非法日期"
run_cli "非法分类校验" add --amount 10.00 --category "   " --date 2026-08-16 --note "非法空分类"

run_cli "新增收入账目" add --amount 8000.00 --category 工资 --date 2026-08-01 --note "八月工资"
run_cli "新增支出账目" add --amount -38.50 --category 餐饮 --date 2026-08-16 --note "午饭"
run_cli "新增交通支出" add --amount -20.00 --category 交通 --date 2026-08-15 --note "地铁"

income_output="$(docker run --rm \
  --user "$(id -u):$(id -g)" \
  -v "$TMP:/data" \
  -e BOOKKEEPING_DATA=/data/ledger.json \
  bookkeeping-cli:verify add \
  --amount 120.50 --category 奖金 --date 2026-08-16 --note "项目奖金" 2>&1)"
income_status=$?
printf '\n### 新增待删除账目\n$ bookkeeping add --amount 120.50 --category 奖金 --date 2026-08-16 --note "项目奖金"\n%s\nexit=%s\n' \
  "$income_output" "$income_status" >> "$LOG"
printf '%s\n' "$income_output"

delete_id="$(printf '%s\n' "$income_output" | sed -n 's/^已新增账目: \([^ ]*\) |.*/\1/p')"
if [[ -z "$delete_id" ]]; then
  printf '未能从新增输出中解析 id\n' >> "$LOG"
  exit 1
fi

run_cli "查看账目列表" list
run_cli "按分类过滤账目" list --category 餐饮
run_cli "查看本月汇总" summary --month 2026-08
run_cli "按分类统计本月" category --month 2026-08
run_cli "按分类统计全部" category
run_cli "删除待删除账目" delete --id "$delete_id"
run_cli "查看删除后的本月汇总" summary --month 2026-08
run_cli "删除不存在的账目" delete --id not-exists

printf '\n[%s] verification completed: %s\n' "$(date '+%F %T')" "$LOG"
