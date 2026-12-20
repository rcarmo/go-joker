#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
source scripts/project-env.sh
root=$PWD
scratch=$(mktemp -d "$TMPDIR/bootstrap-regeneration-XXXXXX")
trap 'rm -rf -- "$scratch"' EXIT

"${GO:-go}" build -tags gen_code -o "$scratch/gen" ./core/gen/codegen
for batch in first second; do
  mkdir "$scratch/$batch"
  ln -s "$root/core/data" "$scratch/$batch/data"
done
(cd "$scratch/first"; "$scratch/gen")

# Build with the new files, leaving the checked-in payloads untouched.
python3 - "$root" "$scratch/first" > "$scratch/overlay.json" <<'PY'
import json
from pathlib import Path
import sys

root, generated = map(Path, sys.argv[1:])
files = [generated / "a_generated_bootstrap_payloads.go", *sorted((generated / "generated").glob("*.go"))]
assert len(files) > 1, "missing generated manifests and linter data"
print(json.dumps({"Replace": {str(root / "core" / f.relative_to(generated)): str(f) for f in files}}))
PY

# The generated files must also support building the next generator.
"${GO:-go}" build -overlay "$scratch/overlay.json" -tags gen_code -o "$scratch/regenerated-gen" ./core/gen/codegen
(cd "$scratch/second"; "$scratch/regenerated-gen")
cmp "$scratch/first/a_generated_bootstrap_payloads.go" "$scratch/second/a_generated_bootstrap_payloads.go"
diff -qr "$scratch/first/generated" "$scratch/second/generated"
echo "Bootstrap generation is reproducible using the regenerated files."

export CLI_BIN="$scratch/joker"
"${GO:-go}" build -overlay "$scratch/overlay.json" -o "$CLI_BIN" ./cmd/joker
"${GO:-go}" test -overlay "$scratch/overlay.json" ./core ./core/generated -count=1 \
  -run 'TestRuntimeAudit|TestCanonicalCompat|TestPublicType|TestGenerated'
for suite in linter flag eval formatter; do
  "tools/scripts/$suite-tests.sh" </dev/null
  printf '%s fixtures passed with regenerated bootstrap.\n' "$suite"
done
