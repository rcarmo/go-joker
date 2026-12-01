#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/../../scripts/project-env.sh" || exit 1
GO=${GO:-go}

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
OUT_DIR="${1:-${ROOT_DIR}/benchmarks/compare/out/latest}"

mkdir -p "${OUT_DIR}"
rm -f \
  "${OUT_DIR}"/{python,bun,goja,letgo,report,result-validation,letgo-suite-report}.{txt,err} \
  "${OUT_DIR}"/{direct-comparison,letgo-suite-comparison}.md \
  "${OUT_DIR}/letgo-suite-results.json" \
  "${OUT_DIR}/go-joker"

echo "[compare] output dir: ${OUT_DIR}"

run_capture() {
  local name="$1"
  shift
  local out_file="${OUT_DIR}/${name}.txt"
  local err_file="${OUT_DIR}/${name}.err"

  echo "[compare] running ${name}: $*"
  if "$@" >"${out_file}" 2>"${err_file}"; then
    rm -f "${err_file}"
    echo "[compare] ${name}: ok"
  else
    echo "[compare] ${name}: skipped/failed (see ${err_file})"
    printf "# SKIPPED: command failed: %s\n" "$*" >"${out_file}"
  fi
}

if command -v python3 >/dev/null 2>&1; then
  run_capture python python3 "${ROOT_DIR}/benchmarks/cross_lang_bench.py"
else
  printf "# SKIPPED: python3 not found\n" >"${OUT_DIR}/python.txt"
fi

if command -v bun >/dev/null 2>&1; then
  run_capture bun bun "${ROOT_DIR}/benchmarks/cross_lang_bench.js"
elif command -v node >/dev/null 2>&1; then
  run_capture bun node "${ROOT_DIR}/benchmarks/cross_lang_bench.js"
else
  printf "# SKIPPED: bun/node not found\n" >"${OUT_DIR}/bun.txt"
fi

if command -v "$GO" >/dev/null 2>&1; then
  GOJA_TMP="${OUT_DIR}/goja-tmp"
  rm -rf "${GOJA_TMP}"
  mkdir -p "${GOJA_TMP}"
  # Remove build-ignore tag so the file can be run inside the temp module.
  grep -v '^//go:build ignore$' "${ROOT_DIR}/tools/benchmarks/cross_lang_bench_goja.go" > "${GOJA_TMP}/main.go"
  cat >"${GOJA_TMP}/go.mod" <<'EOF'
module goja-compare-temp

go 1.25.0

require github.com/dop251/goja v0.0.0-20260311135729-065cd970411c
EOF

  echo "[compare] running goja: go run (temp module)"
  if (cd "${GOJA_TMP}" && "$GO" mod tidy && "$GO" run ./main.go) >"${OUT_DIR}/goja.txt" 2>"${OUT_DIR}/goja.err"; then
    rm -f "${OUT_DIR}/goja.err"
    echo "[compare] goja: ok"
  else
    echo "[compare] goja: skipped/failed (see ${OUT_DIR}/goja.err)"
    printf "# SKIPPED: command failed: go run ./main.go (temp goja module)\n" >"${OUT_DIR}/goja.txt"
  fi
  rm -rf "${GOJA_TMP}"
else
  printf "# SKIPPED: go not found\n" >"${OUT_DIR}/goja.txt"
fi

if command -v lg >/dev/null 2>&1; then
  run_capture letgo lg "${ROOT_DIR}/benchmarks/cross_lang_bench.clj"
elif command -v let-go >/dev/null 2>&1; then
  run_capture letgo let-go "${ROOT_DIR}/benchmarks/cross_lang_bench.clj"
else
  printf "# SKIPPED: lg/let-go not found\n" >"${OUT_DIR}/letgo.txt"
fi

if command -v "$GO" >/dev/null 2>&1; then
  echo "[compare] validating runtime result payloads"
  "$GO" run "${ROOT_DIR}/benchmarks/compare/validate_results.go" \
    "${OUT_DIR}/python.txt" \
    "${OUT_DIR}/bun.txt" \
    "${OUT_DIR}/goja.txt" \
    "${OUT_DIR}/letgo.txt" | tee "${OUT_DIR}/result-validation.txt"

  run_capture report "$GO" run "${ROOT_DIR}/benchmarks/compare/render_table.go" \
    -history "${ROOT_DIR}/benchmarks/benchmark-history.json" \
    -python "${OUT_DIR}/python.txt" \
    -bun "${OUT_DIR}/bun.txt" \
    -goja "${OUT_DIR}/goja.txt" \
    -letgo "${OUT_DIR}/letgo.txt" \
    -out "${OUT_DIR}/direct-comparison.md"

  GOJOKER_COMPARE_BIN="${PROJECT_TMP_ROOT}/build/compare-go-joker"
  echo "[compare] building go-joker for let-go suite: ${GOJOKER_COMPARE_BIN}"
  "$GO" build -o "${GOJOKER_COMPARE_BIN}" "${ROOT_DIR}/cmd/joker"
  GOJOKER_BIN="${GOJOKER_COMPARE_BIN}" run_capture letgo-suite-report "$GO" run "${ROOT_DIR}/benchmarks/compare/run_letgo_suite.go" \
    -bench-dir "${ROOT_DIR}/benchmarks/compare/letgo_suite" \
    -out "${OUT_DIR}/letgo-suite-comparison.md" \
    -json "${OUT_DIR}/letgo-suite-results.json"
else
  printf "# SKIPPED: go not found\n" >"${OUT_DIR}/direct-comparison.md"
  printf "# SKIPPED: go not found\n" >"${OUT_DIR}/letgo-suite-comparison.md"
fi

echo "[compare] done"
