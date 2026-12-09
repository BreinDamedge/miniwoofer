#!/usr/bin/env bash
set -e

export GOOS=js
export GOARCH=wasm

go build -o web/main.wasm ./cmd/miniwasmfer
