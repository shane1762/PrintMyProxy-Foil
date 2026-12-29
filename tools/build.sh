#!/usr/bin/env bash
set -euo pipefail
root="$PWD"
test "$GITHUB_RUN_ID" -gt 120
mkdir out
(
  cd original
  git apply --check "$root/foil.patch"
  git apply "$root/foil.patch"
  grep -Fq 'separateSheets(sortedSlots, paginate)' src/hooks/usePreviewData.ts
  grep -q HAS_MPCFILL src/components/Preview/Card/ChangePrintDialog.tsx
  grep -q '/native/mpcfill/' src/queries/mpcfill/client.ts
  grep -q isFoil src/utils/transfer/schema.ts
  export TAURI_ENV_PLATFORM=windows
  npm ci
  npm run test:run
  npm run build
  cp -R dist-desktop "$root/win/site"
  tar --exclude=.git --exclude=node_modules --exclude=dist-desktop --exclude=.husky/_ --exclude='*.tsbuildinfo' -czf "$root/out/modified-source.tar.gz" src public test src-tauri *.ts *.json *.html LICENSE
)
(
  cd win
  node -p "require('../original/package.json').version" > upstream.txt
  cp ../RELEASE.md notes.txt
  sed -i "s/^const build = 120$/const build = $GITHUB_RUN_ID/" update.go
  grep -qx "const build = $GITHUB_RUN_ID" update.go
  go run github.com/akavel/rsrc@v0.10.2 -manifest app.manifest -ico ../original/src-tauri/icons/icon.ico -o app_windows_amd64.syso
  go test -buildvcs=false ./...
  GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o ../out/PrintMyProxy-Foil.exe .
  grep -aFq "<dpiAwareness" ../out/PrintMyProxy-Foil.exe
)
