#!/usr/bin/env bash
set -euo pipefail
VERSION="${CI_COMMIT_TAG#v}"
HEADER="## [$VERSION]"

awk -v hdr="$HEADER" '
  index($0, hdr) == 1 {flag=1; next}
  /^## \[/ && flag {exit}
  flag {print}
' CHANGELOG.md > /tmp/release_notes.md

if [ ! -s /tmp/release_notes.md ]; then
  echo "⚠️  Aucune section trouvée pour \"$HEADER\" dans CHANGELOG.md" >&2
  exit 1
fi

cat /tmp/release_notes.md
