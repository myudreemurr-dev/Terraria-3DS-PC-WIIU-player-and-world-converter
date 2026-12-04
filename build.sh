#!/usr/bin/env bash
# Cross-compiles the Windows GUI from Linux/macOS (needs Go >= 1.24 and rsrc).
#   go install github.com/akavel/rsrc@latest
set -euo pipefail
mkdir -p dist
rsrc -manifest app.manifest -arch amd64 -o rsrc_windows_amd64.syso   # enables Windows visual styles (required by walk)
build() { GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui -s -w $2" -o "dist/$1" .; }
build TerrariaConverter.exe ""                       # language follows Windows UI language, or --lang en|fr
build TerrariaConverter-EN.exe "-X main.defLang=en"  # English by default
build TerrariaConvertisseur-FR.exe "-X main.defLang=fr"
# Command-line test tool (Linux/macOS): go build -o conv_cli .
