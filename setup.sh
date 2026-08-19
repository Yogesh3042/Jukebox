#!/bin/bash

set -e

if [ -f .env ]; then
  set -a
  . ./.env
  set +a
fi

PORT="${PORT:-8080}"

echo "========================================"
echo "      JUKEBOX - PROJECT SETUP"
echo "========================================"

echo ""
echo "[1/6] Checking Go..."
go version

echo ""
echo "[2/6] Checking Docker..."
docker --version

echo ""
echo "[3/6] Checking PostgreSQL container..."
docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"

echo ""
echo "[4/6] Checking port ${PORT}..."
if command -v lsof >/dev/null 2>&1; then
  existing_pid="$(lsof -t -iTCP:"$PORT" -sTCP:LISTEN 2>/dev/null || true)"
  if [ -n "$existing_pid" ]; then
    echo "Stopping existing Jukebox process on port ${PORT} (PID ${existing_pid})..."
    kill "$existing_pid" 2>/dev/null || true
    kill -9 "$existing_pid" 2>/dev/null || true
  fi
elif command -v ss >/dev/null 2>&1; then
  if ss -lnt "( sport = :${PORT} )" 2>/dev/null | grep -q LISTEN; then
    echo "Port ${PORT} is already in use. Please stop the process or set PORT to another value."
    exit 1
  fi
fi

echo ""
echo "[5/6] Downloading Go dependencies..."
go mod tidy

echo ""
echo "[6/6] Formatting and building application..."
gofmt -w ./cmd ./internal
go build ./...

echo ""
echo "========================================"
echo "       BUILD SUCCESSFUL"
echo "========================================"
echo ""
echo "Starting Jukebox server..."
echo ""

go run ./cmd/server
