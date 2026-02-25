#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "$0")" && pwd)
BACKEND_DIR="$ROOT_DIR/backend"
FRONTEND_DIR="$ROOT_DIR/frontend"

BACKEND_PID=""
FRONTEND_PID=""

cleanup() {
  if [[ -n "$FRONTEND_PID" ]] && kill -0 "$FRONTEND_PID" 2>/dev/null; then
    kill "$FRONTEND_PID"
  fi
  if [[ -n "$BACKEND_PID" ]] && kill -0 "$BACKEND_PID" 2>/dev/null; then
    kill "$BACKEND_PID"
  fi
}

trap cleanup EXIT INT TERM

echo "Starting backend on http://localhost:8080"
go run "$BACKEND_DIR/main.go" &
BACKEND_PID=$!

if ! command -v npx >/dev/null 2>&1; then
  echo "npx is required to serve the frontend. Please install Node.js."
  exit 1
fi

echo "Starting frontend on http://localhost:5173"
npx http-server "$FRONTEND_DIR" -p 5173 -P "http://localhost:8080" &
FRONTEND_PID=$!

wait "$BACKEND_PID" "$FRONTEND_PID"
