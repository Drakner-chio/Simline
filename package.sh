#!/bin/sh
# Builds dist/Simline.zip: the program for Windows and the two addon folders.
set -eu
cd "$(dirname "$0")"
rm -rf dist
mkdir -p dist/Simline/AddOns dist/Simline/Programm
(cd tool && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ${SIMLINE_GOFLAGS:-} -trimpath -ldflags "-s -w" -o ../dist/Simline/Programm/Simline.exe .)
cp -r addon/Simline addon/SimlineData dist/Simline/AddOns/
sed 's/$/\r/' docs/LIESMICH.txt > dist/Simline/LIESMICH.txt
(cat LICENSE; echo; cat THIRD_PARTY.md) | sed 's/$/\r/' > dist/Simline/LIZENZEN.txt
(cd dist && zip -qr Simline.zip Simline)
