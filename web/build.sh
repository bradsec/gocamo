#!/bin/sh
set -eu
CDPATH='' cd -P "$(dirname "$0")/.."
rm -rf web/dist
mkdir web/dist
cp -R web/fonts web/icons web/index.html web/404.html web/icon.svg web/wordmark.svg \
    web/manifest.webmanifest web/sitemap.xml web/style.css web/saver.css \
    web/app.js web/preview.js web/saver.js web/engine.js web/worker.js web/dist/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/dist/
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o web/dist/gocamo.wasm ./cmd/wasm
cp colors.json web/dist/
