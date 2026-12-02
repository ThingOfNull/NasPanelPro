#!/bin/sh
set -eu
cd "$(dirname "$0")"

if [ "${SKIP_WEBUI:-0}" != "1" ] && command -v npm >/dev/null 2>&1; then
  echo "==> Building WebUI -> internal/server/webui-dist"
  (cd webui && npm install && npm run build)
else
  echo "==> Skipping WebUI build"
fi

echo "==> Building pure-Go naspanel binary (CGO_ENABLED=0)"
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o naspanel ./cmd/naspanel
echo "==> Done: ./naspanel"
