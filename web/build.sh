#!/bin/sh
set -eu
CDPATH='' cd -P "$(dirname "$0")/.."
rm -rf web/dist
mkdir web/dist
for file in web/*; do
    case ${file##*/} in
        dist|test|build.sh|node_modules|package*.json|yarn.lock|pnpm-lock.yaml) continue ;;
    esac
    cp -R "$file" web/dist/
done
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/dist/
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o web/dist/gocamo.wasm ./cmd/wasm
cp colors.json web/dist/
