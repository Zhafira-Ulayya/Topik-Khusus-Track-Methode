#!/usr/bin/env bash
# setup.sh — bootstrap the project and verify dependencies.

set -euo pipefail

echo "==> Copying environment template…"
if [ ! -f .env ]; then
  cp .env.example .env
  echo "    Created .env from .env.example"
else
  echo "    .env already exists, skipping"
fi

echo "==> Downloading Go modules…"
go mod tidy

echo "==> Verifying Redis connectivity…"
if command -v redis-cli &>/dev/null; then
  if redis-cli ping | grep -q "PONG"; then
    echo "    Redis is running ✓"
  else
    echo "    ⚠ Redis is installed but not responding. Please start the Redis server."
  fi
else
  echo "    ⚠ redis-cli not found. Ensure Redis is installed and running."
fi

echo ""
echo "Setup complete! Run the server with:"
echo "  make run"
