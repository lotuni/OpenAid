#!/usr/bin/env bash
set -euo pipefail

cmd="${1:-}"

wait_api() {
  local base_url="$1"
  local timeout_sec="${2:-180}"
  local elapsed=0

  echo "Waiting for API at ${base_url} (initial seed may take a few minutes)..."
  until curl -fsS "${base_url}/" >/dev/null 2>&1; do
    if [ "$elapsed" -ge "$timeout_sec" ]; then
      echo "Timed out waiting for ${base_url}/ after ${timeout_sec}s" >&2
      exit 1
    fi
    sleep 2
    elapsed=$((elapsed + 2))
  done
  echo "API is ready."
}

replay_flood() {
  local base_url="$1"
  echo "Replaying demo flood..."
  curl -fsS -X POST "${base_url}/api/demo/flood/replay" \
    -H "Authorization: Bearer demo-municipality"
  echo ""
}

start_frontend() {
  local fe_dir="$1"
  local mode="${2:-live}"

  if [ ! -d "${fe_dir}/node_modules" ]; then
    echo "Installing frontend dependencies..."
    npm --prefix "$fe_dir" ci
  fi

  echo "Starting frontend (${mode})..."
  if [ "$mode" = "mock" ]; then
    VITE_USE_MOCK=true npm --prefix "$fe_dir" run dev
  else
    npm --prefix "$fe_dir" run dev
  fi
}

case "$cmd" in
  wait-api)
    wait_api "${2:?base_url required}" "${3:-180}"
    ;;
  replay-flood)
    replay_flood "${2:?base_url required}"
    ;;
  start-frontend)
    start_frontend "${2:?fe_dir required}" "${3:-live}"
    ;;
  *)
    echo "Usage: $0 {wait-api|replay-flood|start-frontend}" >&2
    exit 1
    ;;
esac