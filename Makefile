SHELL := /bin/bash

GO ?= go
# Latest stable release, updated together with go.mod and CI. No older override.
GO_TOOLCHAIN := go1.27.3
override GOTOOLCHAIN := $(GO_TOOLCHAIN)
export GOTOOLCHAIN
ifeq ($(origin PROJECT_ORIGINAL_TMPDIR),undefined)
PROJECT_ORIGINAL_TMPDIR := $(TMPDIR)
endif
export PROJECT_ORIGINAL_TMPDIR
ifneq ($(origin PROJECT_TMP_BASE),undefined)
export PROJECT_TMP_BASE
endif
override PROJECT_TMP_ROOT := $(shell scripts/project-tmp.sh make-root "$(PROJECT_TMP_BASE)" "$(origin PROJECT_TMP_BASE)" "$(PROJECT_TMP_ROOT)" "$(origin PROJECT_TMP_ROOT)" "$(PROJECT_ORIGINAL_TMPDIR)")
ifeq ($(strip $(PROJECT_TMP_ROOT)),)
$(error No valid project temporary root)
endif
# Resolve before child TMPDIR export; invalid explicit roots fail, never fall back.
PROFILE_ROOT ?= $(PROJECT_TMP_ROOT)/runs/profiles
PROFILE_MEM_RATE ?= 524288
PROFILE_TESTS ?= 0
PROFILE_CONCLUSIONS_ROOT ?= $(CURDIR)/.cache/profile-conclusions
export GO PROFILE_ROOT PROFILE_MEM_RATE PROFILE_CONCLUSIONS_ROOT PROFILE_TESTS
GO_TEST := scripts/test-profile.sh
SDL_LIBRARY ?= /usr/lib/x86_64-linux-gnu/libSDL2-2.0.so.0
SDL_SCREENSHOT ?= docs/images/sdl-fluid.png
SDL_WASM_SCREENSHOT ?= docs/images/sdl-wasm-fluid.png
override TMPDIR := $(PROJECT_TMP_ROOT)/runs/tmp
override GOTMPDIR := $(PROJECT_TMP_ROOT)/runs/go-build
export TMPDIR
export GOTMPDIR
GOCACHE ?= $(PROJECT_TMP_ROOT)/cache/go-build
GOMODCACHE ?= $(PROJECT_TMP_ROOT)/cache/go-mod
GOPATH := $(PROJECT_TMP_ROOT)/cache/gopath
GOBIN := $(PROJECT_TMP_ROOT)/cache/go-tools
PLAYWRIGHT_BROWSERS_PATH := $(PROJECT_TMP_ROOT)/cache/ms-playwright
BUN_INSTALL_CACHE_DIR := $(PROJECT_TMP_ROOT)/cache/bun
npm_config_cache := $(PROJECT_TMP_ROOT)/cache/npm
TMP := $(TMPDIR)
TEMP := $(TMPDIR)
export PROJECT_TMP_ROOT GOCACHE GOMODCACHE GOPATH GOBIN PLAYWRIGHT_BROWSERS_PATH BUN_INSTALL_CACHE_DIR npm_config_cache TMP TEMP
# Source the same checked environment for every recipe and subprocess.
SHELL := $(CURDIR)/scripts/project-shell.sh
TOOLBIN := $(GOBIN)
STATICCHECK_BIN ?= $(TOOLBIN)/staticcheck
GOLANGCI_LINT_BIN ?= $(TOOLBIN)/golangci-lint
GOVULNCHECK_BIN ?= $(TOOLBIN)/govulncheck
ACTIONLINT_VERSION ?= v1.7.7

BENCH_REGEX ?= BenchmarkCLBG(NBody|Mandelbrot|SpectralNorm|BinaryTrees|FannkuchRedux)
COMPARE_OUT ?= benchmarks/compare/out/latest
DOCS_JOKER_BIN ?= $(PROJECT_TMP_ROOT)/build/go-joker-docs
PARITY_OUT ?= docs/DIVERGENCE_MATRIX.md
CLI_BIN ?= $(PROJECT_TMP_ROOT)/build/joker
export CLI_BIN
DIST_DIR ?= $(PROJECT_TMP_ROOT)/build/dist
RELEASE_BINARY ?= $(PROJECT_TMP_ROOT)/build/joker-$(GOOS)-$(GOARCH)
RELEASE_ASSET_DIR ?= $(PROJECT_TMP_ROOT)/build/releases/$(TAG)
GH_REPO ?= rcarmo/go-joker
PROFILE_RUN ?=
PROFILE_NOTE ?=
TAG ?= $(shell sed -n 's/^const VERSION = "\(.*\)"/\1/p' core/runtime/version.go)
REVISION ?= $(shell git rev-parse HEAD)
RUN_ID ?=
DIST_PLATFORMS ?= linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

TEST_PKGS ?= ./...
TEST_TIMEOUT ?= 20m
TEST_COUNT ?= 1
TEST_SHUFFLE ?= off
RACE_STRESS_COUNT ?= 20
RELEASE_BENCH_PATTERN ?= ^Benchmark(Fib20|Tak|LoopRecur1M|ReduceRange10K|ClosureCapture|MapAssoc100|VectorConj100|TransducePipeline)$$
RELEASE_BENCH_COUNT ?= 10
RELEASE_BENCH_TIME ?= 500ms
BENCH_OUT ?= .cache/benchmarks/candidate.txt
BENCH_BASELINE ?=
BENCH_REPORT ?= .cache/benchmarks/benchstat.txt

.PHONY: clean-cache project-paths ffi-cli ffi-check sdl-fluid sdl-fluid-screenshot sdl-wasm-fluid sdl-wasm-fluid-screenshot help cli dist clean-dist tools test test-repro test-short test-core test-std vet staticcheck-sa lint workflow-lint workflow-policy-check vuln race race-stress bench-sanity benchmark-capture benchmark-compare compare-bench compare-clean coverage coverage-summary docs docs-verify docs-command-check notebook-check notebook-browser-smoke notebook-screenshot examples-check ai-check docs-paths-check release-hygiene-check release-supply-chain-check module-consumer-check release-check pretag-check docs-check generated-check generated-bootstrap-check import-identity-check non-goals-check layout-check native-int-check error-handling-check benchmark-docs-check refactor-internals-check core-contract-check runtime-contract-check std-contract-check parity jank-subset bb-compat audit-fast audit

help:
	@echo "Available targets:"
	@echo ""
	@echo "Command-producing targets (build usable binaries):"
	@echo "  make cli            # Build the local joker CLI => $(CLI_BIN)"
	@echo "  make dist           # Build release CLIs => $(DIST_DIR)/joker-<os>-<arch>[.exe]"
	@echo "  make clean-dist     # Remove $(DIST_DIR)/ release binaries"
	@echo "  make ffi-cli        # Default no-cgo joker.ffi CLI"
	@echo "  make ffi-check      # Profiled ABI + fluid solver tests"
	@echo "  make sdl-wasm-fluid # Mixed SDL/FFI/compiled-WASM fluid host"
	@echo "  make sdl-wasm-fluid-screenshot # Profile and capture the compiled-WASM sample"
	@echo "  make sdl-fluid      # SDL2 fluid example host (no cgo)"
	@echo "  make sdl-fluid-screenshot # Xvfb render/readback with CPU/heap profiles"
	@echo ""
	@echo "Targets that consume the local CLI artifact ($(CLI_BIN)):"
	@echo "  make parity         # Build $(CLI_BIN), then run Clojure parity tests"
	@echo "  make jank-subset    # Build $(CLI_BIN), then run imported jank subset"
	@echo ""
	@echo "Targets that build a temporary CLI internally for checks/docs:"
	@echo "  make docs           # Build temp CLI => $(DOCS_JOKER_BIN), then regenerate tracked HTML docs"
	@echo "  make docs-verify    # Generate docs in isolation and compare without modifying tracked files"
	@echo "  make docs-command-check # Build temp CLI => $(DOCS_JOKER_BIN), then smoke-test doc queries"
	@echo "  make notebook-check # Build temp CLI => $(DOCS_JOKER_BIN), then verify notebook CLI/schema"
	@echo "  make notebook-browser-smoke # Build temp CLI => $(DOCS_JOKER_BIN), then run Playwright smoke test"
	@echo "  make notebook-screenshot # Build temp CLI => $(DOCS_JOKER_BIN), then capture notebook screenshot"
	@echo ""
	@echo "Test and audit targets:"
	@echo "  make tools          # Install/update audit tools (staticcheck, golangci-lint, govulncheck)"
	@echo "  Pre-release Go checks capture profiles; review/tune then immediately dispose raw data."
	@echo "  make test           # Ordinary development tests; PROFILE_TESTS=1 for capture"
	@echo "  make test-repro     # Reproducible tests: no shuffle, no cache"
	@echo "  make test-short     # Reproducible short test run"
	@echo "  make test-core      # Reproducible core test run"
	@echo "  make test-std       # Reproducible std/* test run"
	@echo "  make vet            # Run go vet"
	@echo "  make staticcheck-sa # Run staticcheck SA checks"
	@echo "  make lint           # Run focused golangci-lint profile"
	@echo "  make workflow-lint  # Run pinned actionlint against GitHub workflows"
	@echo "  make workflow-policy-check # Guard Actions cleanup/retention policy"
	@echo "  make vuln           # Run govulncheck"
	@echo "  make race           # Run race tests on critical packages"
	@echo "  make race-stress    # Repeat shuffled interning, namespace, and tagged-reader race tests"
	@echo "  make bench-sanity   # Run CLBG benchmark sanity subset"
	@echo "  make benchmark-capture BENCH_OUT=... # Capture repeated release benchmark samples"
	@echo "  make benchmark-compare BENCH_BASELINE=... [BENCH_OUT=...] # benchstat + regression policy"
	@echo "  make coverage       # Run package coverage and generated-file-aware summary"
	@echo "  make docs-check     # Generate docs + verify new namespace/feature coverage"
	@echo "  make examples-check # Run runnable examples smoke checks"
	@echo "  make docs-paths-check # Guard stale moved-example paths in docs/examples"
	@echo "  make release-hygiene-check # Verify VERSION/README/release-note consistency"
	@echo "  make release-supply-chain-check # Verify checksums/SBOM/provenance workflow contracts"
	@echo "  make module-consumer-check # Verify versioned Go imports from an offline external consumer"
	@echo "  make release-check  # Canonical local and CI release gate"
	@echo "  make pretag-check   # release-check plus optional browser smoke"
	@echo "  make generated-check # Verify generated-file boundary guardrails"
	@echo "  make generated-bootstrap-check # Verify generated bootstrap manifest equivalence"
	@echo "  make bootstrap-regeneration-check # Regenerate twice and test the resulting CLI in scratch"
	@echo "  make import-identity-check # Verify internal imports use github.com/rcarmo/go-joker/v42"
	@echo "  make non-goals-check # Verify explicit non-goals remain documented"
	@echo "  make layout-check    # Verify top-level refactor layout invariants"
	@echo "  make native-int-check # Verify 32-bit/native-int audit TODOs are closed"
	@echo "  make error-handling-check # Verify close/process/raw-error audit guardrails"
	@echo "  make benchmark-docs-check # Verify benchmark docs/code stay in sync"
	@echo "  make refactor-internals-check # Run tests for extracted core helper subpackages"
	@echo "  make core-contract-check # Run object/protocol contract tests that gate future core splits"
	@echo "  make runtime-contract-check # Run IR/runtime execution-envelope contract tests"
	@echo "  make std-contract-check # Run focused std native-boundary contract tests"
	@echo "  make bb-compat      # Run portable Babashka compatibility fixture suite"
	@echo "  make compare-bench  # Run cross-runtime + let-go-suite comparison sub-project"
	@echo "  make compare-clean  # Remove generated comparison outputs"
	@echo "  make audit-fast     # test + vet + staticcheck + lint + vuln"
	@echo "  make audit          # full audit-fast + race + bench-sanity"

cli:
	@mkdir -p "$(TMPDIR)" "$(GOTMPDIR)" $$(dirname "$(CLI_BIN)")
	$(GO) build -o $(CLI_BIN) ./cmd/joker

ffi-cli:
	@mkdir -p "$(TMPDIR)" "$(GOTMPDIR)"
	CGO_ENABLED=0 $(GO) build -o $(PROJECT_TMP_ROOT)/build/joker-ffi ./cmd/joker

ffi-check:
	CGO_ENABLED=0 $(GO_TEST) ./std/ffi ./examples/graphics/sdl-fluid/internal/fluid -- -count=1
	$(MAKE) ffi-cli
	tests/verify_ffi_binary.sh $(PROJECT_TMP_ROOT)/build/joker-ffi

sdl-fluid:
	@mkdir -p "$(TMPDIR)" "$(GOTMPDIR)"
	CGO_ENABLED=0 $(GO) build -o $(PROJECT_TMP_ROOT)/build/sdl-fluid ./examples/graphics/sdl-fluid

sdl-fluid-screenshot: sdl-fluid
	@set -e; mkdir -p "$(PROFILE_ROOT)"; run=$$(mktemp -d "$(PROFILE_ROOT)/run-sdl-XXXXXX"); \
	cp "$(PROJECT_TMP_ROOT)/build/sdl-fluid" "$$run/sdl-fluid"; \
	xvfb-run -a "$$run/sdl-fluid" -library "$(SDL_LIBRARY)" -frames 240 -screenshot "$(SDL_SCREENSHOT)" -cpuprofile "$$run/cpu.pprof" -memprofile "$$run/heap.pprof"; \
	$(GO) tool pprof -top -cum "$$run/sdl-fluid" "$$run/cpu.pprof" > "$$run/cpu.txt"; \
	$(GO) tool pprof -top -alloc_space "$$run/sdl-fluid" "$$run/heap.pprof" > "$$run/alloc_space.txt"; \
	$(GO) tool pprof -top -alloc_objects "$$run/sdl-fluid" "$$run/heap.pprof" > "$$run/alloc_objects.txt"; \
	echo "Review $$run, then scripts/dispose-profiles.sh $$run 'concise findings'"

sdl-wasm-fluid:
	@mkdir -p "$(TMPDIR)" "$(GOTMPDIR)"
	CGO_ENABLED=0 $(GO) build -o $(PROJECT_TMP_ROOT)/build/sdl-wasm-fluid ./examples/graphics/sdl-wasm-fluid

sdl-wasm-fluid-screenshot: sdl-wasm-fluid
	@set -e; mkdir -p "$(PROFILE_ROOT)"; run=$$(mktemp -d "$(PROFILE_ROOT)/run-sdl-wasm-XXXXXX"); \
	cp "$(PROJECT_TMP_ROOT)/build/sdl-wasm-fluid" "$$run/host"; \
	xvfb-run -a "$$run/host" -library "$(SDL_LIBRARY)" -wasm-engine compiler -frames 300 -screenshot "$(SDL_WASM_SCREENSHOT)" -cpuprofile "$$run/cpu.pprof" -memprofile "$$run/heap.pprof"; \
	$(GO) tool pprof -top -cum "$$run/host" "$$run/cpu.pprof" > "$$run/cpu.txt"; \
	$(GO) tool pprof -top -alloc_space "$$run/host" "$$run/heap.pprof" > "$$run/alloc_space.txt"; \
	$(GO) tool pprof -top -alloc_objects "$$run/host" "$$run/heap.pprof" > "$$run/alloc_objects.txt"; \
	echo "Review $$run, then scripts/dispose-profiles.sh $$run 'concise findings'"

clean-dist:
	@case "$(DIST_DIR)" in "$(PROJECT_TMP_ROOT)/build/"*) ;; *) echo "Refusing cleanup outside project build root" >&2; exit 1;; esac
	rm -rf -- "$(DIST_DIR)"

dist: clean-dist
	@mkdir -p "$(TMPDIR)" "$(GOTMPDIR)" $(DIST_DIR)
	@set -euo pipefail; \
	for platform in $(DIST_PLATFORMS); do \
		goos=$${platform%/*}; goarch=$${platform#*/}; ext=""; \
		if [ "$$goos" = "windows" ]; then ext=".exe"; fi; \
		out="$(DIST_DIR)/joker-$$goos-$$goarch$$ext"; \
		echo "building $$out"; \
		GOOS=$$goos GOARCH=$$goarch CGO_ENABLED=0 $(GO) build -ldflags="-s -w" -o "$$out" ./cmd/joker; \
	done

tools:
	@echo "Installing/updating audit tooling..."
	@$(GO) install honnef.co/go/tools/cmd/staticcheck@latest
	@$(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@$(GO) install golang.org/x/vuln/cmd/govulncheck@latest

test:
	$(GO_TEST) $(TEST_PKGS) --

test-repro:
	$(GO_TEST) $(TEST_PKGS) -- -count=$(TEST_COUNT) -shuffle=$(TEST_SHUFFLE) -timeout=$(TEST_TIMEOUT)

test-short:
	$(GO_TEST) $(TEST_PKGS) -- -short -count=$(TEST_COUNT) -shuffle=$(TEST_SHUFFLE) -timeout=$(TEST_TIMEOUT)

test-core:
	$(GO_TEST) ./core -- -count=$(TEST_COUNT) -shuffle=$(TEST_SHUFFLE) -timeout=$(TEST_TIMEOUT)

test-std:
	$(GO_TEST) ./std/... -- -count=$(TEST_COUNT) -shuffle=$(TEST_SHUFFLE) -timeout=$(TEST_TIMEOUT)

vet:
	$(GO) vet ./...

staticcheck-sa: tools
	$(STATICCHECK_BIN) -checks=SA* ./...

lint: tools
	$(GOLANGCI_LINT_BIN) run --timeout=10m --exclude-files '(^|/)a_.*\.go$$' --disable-all -E govet -E staticcheck

workflow-lint:
	$(GO) run github.com/rhysd/actionlint/cmd/actionlint@$(ACTIONLINT_VERSION)

workflow-policy-check:
	tests/workflow_policy_guard.sh .

vuln: tools
	$(GOVULNCHECK_BIN) ./...

race:
	$(GO_TEST) ./std/jit ./examples/graphics/sdl-wasm-fluid -- -race
	$(GO_TEST) ./core ./core/types/string ./std/runtime ./std/http ./std/pdf -- -race

race-stress:
	$(GO_TEST) ./core/types/string -- -race -shuffle=on -count=$(RACE_STRESS_COUNT)
	$(GO_TEST) ./core -- -race -run 'TestTaggedReadersAreConcurrent|TestEnvNamespaceLookupIsConcurrent' -shuffle=on -count=$(RACE_STRESS_COUNT) -timeout=10m

bench-sanity:
	$(GO_TEST) ./benchmarks/core -- -run '^$$' -bench '$(BENCH_REGEX)' -benchmem -benchtime=1x -count=3

benchmark-capture:
	@mkdir -p "$(dir $(BENCH_OUT))"
	@set -o pipefail; $(GO_TEST) ./benchmarks/core -- -run '^$$' -bench '$(RELEASE_BENCH_PATTERN)' -benchmem -benchtime=$(RELEASE_BENCH_TIME) -count=$(RELEASE_BENCH_COUNT) -timeout=20m | tee "$(BENCH_OUT)"

benchmark-compare:
	@test -n "$(BENCH_BASELINE)" || { echo "BENCH_BASELINE is required" >&2; exit 2; }
	tests/benchmark_compare.sh "$(BENCH_BASELINE)" "$(BENCH_OUT)" "$(BENCH_REPORT)"

compare-bench:
	bash benchmarks/compare/collect.sh $(COMPARE_OUT)

compare-clean:
	rm -rf benchmarks/compare/out/latest

coverage:
	COVERAGE_FILE=$(TMPDIR)/go-joker.cover $(GO_TEST) ./core ./std/... -- -covermode=atomic -timeout $(TEST_TIMEOUT) -count=$(TEST_COUNT)
	tests/coverage_summary.sh $(TMPDIR)/go-joker.cover $(TMPDIR)/go-joker.cover.func

coverage-summary:
	tests/coverage_summary.sh $(TMPDIR)/go-joker.cover $(TMPDIR)/go-joker.cover.func

docs:
	$(GO) build -o $(DOCS_JOKER_BIN) ./cmd/joker
	cd docs && $(DOCS_JOKER_BIN) generate-docs.joke > docs-generation.log && cat docs-generation.log && ! grep -q WARNING docs-generation.log && rm docs-generation.log

docs-verify:
	$(GO) build -o $(DOCS_JOKER_BIN) ./cmd/joker
	tests/docs_generation_guard.sh . $(DOCS_JOKER_BIN)

docs-command-check:
	$(GO_TEST) ./cmd/joker -- -run 'TestRenderDoc|TestQueryDocs' -count=$(TEST_COUNT)
	$(GO) build -o $(DOCS_JOKER_BIN) ./cmd/joker
	$(DOCS_JOKER_BIN) doc joker.core/first | grep -q '# \[`joker.core/first`\]'
	$(DOCS_JOKER_BIN) doc --format json joker.core/first | grep -q '"qualified": "joker.core/first"'
	$(DOCS_JOKER_BIN) doc joker.imaging/pixel | grep -q '# \[`joker.imaging/pixel`\]'

notebook-check:
	$(GO_TEST) ./internal/notebook ./cmd/joker -- -run 'Test.*Notebook|TestEncodeLoad|TestFixtureLoad|TestRunCaptures|TestExportMarkdown|TestDownstream|TestBuildStatus|TestBuildDependencyGraph|TestDependencyCycles|TestUsageMentionsNotebookCommands' -count=$(TEST_COUNT)
	$(GO) build -o $(DOCS_JOKER_BIN) ./cmd/joker
	$(DOCS_JOKER_BIN) notebook --help | grep -q 'notebook new file.edn'
	$(DOCS_JOKER_BIN) notebook --help | grep -q 'notebook demo'
	$(DOCS_JOKER_BIN) notebook --help | grep -q 'notebook run file.edn'
	$(DOCS_JOKER_BIN) notebook --help | grep -q -- '--no-save'
	$(DOCS_JOKER_BIN) notebook --help | grep -q -- '--summary'
	$(DOCS_JOKER_BIN) notebook --help | grep -q -- '--fail-on-error'
	$(DOCS_JOKER_BIN) notebook --help | grep -q 'notebook validate file.edn'
	$(DOCS_JOKER_BIN) notebook --help | grep -q 'notebook status file.edn'
	$(DOCS_JOKER_BIN) notebook --help | grep -q 'notebook deps file.edn'
	$(DOCS_JOKER_BIN) notebook --help | grep -q 'notebook snapshots file.edn'
	$(DOCS_JOKER_BIN) notebook --help | grep -q -- '--token secret'
	$(DOCS_JOKER_BIN) notebook --help | grep -q -- '--readonly'
	$(DOCS_JOKER_BIN) notebook validate tests/notebooks/basic.edn
	$(DOCS_JOKER_BIN) notebook validate tests/notebooks/rich_outputs.edn
	$(DOCS_JOKER_BIN) notebook validate tests/notebooks/dependencies.edn
	$(DOCS_JOKER_BIN) notebook validate examples/notebooks/rich-demo.edn
	$(DOCS_JOKER_BIN) notebook validate examples/notebooks/complex-demo.edn
	$(DOCS_JOKER_BIN) notebook run examples/notebooks/rich-demo.edn --no-save --summary --fail-on-error | grep -q '"success":true'
	$(DOCS_JOKER_BIN) notebook run examples/notebooks/complex-demo.edn --no-save --summary --fail-on-error | grep -q '"success":true'

notebook-browser-smoke:
	$(GO) build -o $(DOCS_JOKER_BIN) ./cmd/joker
	PLAYWRIGHT_BROWSERS_PATH=$(PLAYWRIGHT_BROWSERS_PATH) JOKER_BIN=$(DOCS_JOKER_BIN) bun run scripts/notebook_smoke.ts

notebook-screenshot:
	$(GO) build -o $(DOCS_JOKER_BIN) ./cmd/joker
	PLAYWRIGHT_BROWSERS_PATH=$(PLAYWRIGHT_BROWSERS_PATH) JOKER_BIN=$(DOCS_JOKER_BIN) bun run scripts/notebook_screenshot.ts

bb-compat:
	$(GO_TEST) ./tests -- -run Babashka -count=$(TEST_COUNT) -timeout=120s

generated-check:
	tests/generated_guard.sh .

generated-bootstrap-check:
	$(GO_TEST) ./core ./core/generated -- -run 'TestGeneratedCoreSourceManifestRows|TestGeneratedCoreNamespacesHelper|TestGeneratedCoreNamespacesDriveCoreNamespaceVar' -count=$(TEST_COUNT)

.PHONY: bootstrap-regeneration-check
bootstrap-regeneration-check:
	bash tests/bootstrap_regeneration_check.sh

import-identity-check:
	tests/import_identity_guard.sh .

non-goals-check:
	tests/non_goals_guard.sh .

layout-check:
	tests/layout_guard.sh .

native-int-check:
	tests/native_int_guard.sh .

error-handling-check:
	tests/error_handling_guard.sh .

benchmark-docs-check:
	$(GO) run tools/benchmarks/validate_readme_table.go
	cd benchmarks && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest run_benchmarks_test.py
	PYTHONDONTWRITEBYTECODE=1 python3 -m unittest tests/benchmark_regression_check_test.py

refactor-internals-check:
	$(GO_TEST) ./core/ir ./core/wasm ./core/trace ./core/generated ./core/hashutil ./core/types ./core/types/collections ./core/types/string ./core/types/numerical ./core/osutil ./core/bufferpool ./core/reader -- -count=$(TEST_COUNT)

core-contract-check:
	$(GO_TEST) ./core -- -run 'TestCountedIndexedVectorContract|TestAssociativeMapContract|TestSetContract|TestSortedCollectionContract|TestTransientContract|TestSeqContract|TestInfoAndMetaContract|TestPVObjectSemantics|TestBigIntInt|TestRatioOrInt|TestReadIntegerUsesNativeIntRange|TestFileInfoMapPromotesLargeSize|TestReaderConstructionContract' -count=$(TEST_COUNT) -timeout=120s

runtime-contract-check:
	$(GO_TEST) ./core -- -run 'TestIRExecutionMetadata|TestEscapeAnalysis|TestIRMakeFn|TestIRFunctionCache|TestRuntimeExecutionAdapter|TestExecutorFilesUseRuntimeExecutionAdapter|TestIRCompileFailure|TestNativeHelperEligibility|TestChannelCloseIsIdempotentUnderConcurrency|TestWasmRawInt|TestWasmExecRawIntegerResultUsesNativeRange' -count=$(TEST_COUNT) -timeout=120s
	$(GO_TEST) ./core/runtime -- -run 'TestAgent|TestAtom|TestChannel|TestObjectChannel|TestFuture|TestObjectFuture|TestPromise|TestObjectPromise|TestCheckedMillisecondDuration|TestRunParallel|TestFeatureFlag|TestIRInlineMode|TestIRTypedMapMode|TestGoID' -count=$(TEST_COUNT) -timeout=120s

std-contract-check:
	$(GO_TEST) ./std/... -- -count=$(TEST_COUNT) -timeout=120s

examples-check:
	tests/examples_smoke.sh .

ai-check:
	@mkdir -p $(dir $(CLI_BIN))
	$(GO) build -o $(CLI_BIN) ./cmd/joker
	$(CLI_BIN) --lint examples/ai/joker/ai.joke
	$(CLI_BIN) tests/ai_test.joke

docs-paths-check:
	tests/docs_paths_guard.sh .

release-hygiene-check:
	tests/release_hygiene_guard.sh .

release-supply-chain-check:
	tests/release_supply_chain_guard.sh .

# The checker runs Go itself. Release the build wrapper's lock before invoking it.
module-consumer-check: deps
	@mkdir -p "$(TMPDIR)" "$(GOTMPDIR)"
	$(GO_TEST) ./tools/modulecheck -- -count=1
	@set -e; dir=$$(mktemp -d "$(TMPDIR)/modulecheck-bin-XXXXXX"); \
	trap 'rm -f -- "$$dir/modulecheck"; rmdir -- "$$dir"' EXIT; \
	$(GO) build -o "$$dir/modulecheck" ./tools/modulecheck; \
	"$$dir/modulecheck" .

release-check: export PROFILE_TESTS=1
release-check: toolchain-check public-types-check public-types-generator-test arithmetic-docs-check release-hygiene-check release-supply-chain-check workflow-policy-check ai-check module-consumer-check
	git diff --check
	$(GO) vet ./...
	$(GO_TEST) ./... -- -timeout 10m -count=1
	$(MAKE) docs-check

pretag-check: export PROFILE_TESTS=1
pretag-check: release-check
	@if [ "$${PRETAG_BROWSER_SMOKE:-0}" = "1" ]; then \
		$(MAKE) notebook-browser-smoke; \
	else \
		echo "skipping browser smoke; run PRETAG_BROWSER_SMOKE=1 make pretag-check to include it"; \
	fi

docs-check: docs-verify docs-command-check notebook-check examples-check docs-paths-check release-hygiene-check release-supply-chain-check workflow-policy-check generated-check generated-bootstrap-check import-identity-check non-goals-check layout-check native-int-check error-handling-check benchmark-docs-check refactor-internals-check core-contract-check runtime-contract-check std-contract-check
	test -f docs/refactor/README.md
	test -f docs/refactor/code-structure.md
	test -f docs/refactor/module-structure-audit.md
	test -f docs/refactor/module-structure-followup.md
	test -f docs/refactor/ir-boundary.md
	test -f docs/refactor/ir-program-split.md
	test -f docs/refactor/generated-boundary.md
	test -f docs/refactor/generated-bootstrap-contract.md
	test -f docs/refactor/core-split.md
	test -f docs/refactor/object-protocol-contracts.md
	test -f docs/refactor/runtime-execution-contract.md
	test -f docs/refactor/reader-construction-contract.md
	test -f docs/BABASHKA_SHIM_ASSESSMENT.md
	test -f docs/PORTABILITY_SHIM_ASSESSMENT.md
	test -f docs/BENCHMARK_CI.md
	test -f docs/API_STABILITY.md
	test -f docs/RELEASE_CHECKLIST.md
	test -f docs/RELEASE_SUPPLY_CHAIN.md
	test -f docs/CI_RETENTION.md
	test -f docs/joker.ffi.html
	test -f docs/FFI.md
	test -f docs/joker.imaging.html
	test -f docs/joker.jit.html
	test -f docs/joker.edn.html
	test -f docs/edn.html
	test -f docs/pods.html
	test -f docs/babashka.pods.html
	test -f docs/joker.transit.html
	test -f docs/joker.log.html
	test -f docs/joker.pdf.html
	test -f docs/joker.random.html
	test -f docs/joker.svg.html
	grep -q 'id="joker.log"' docs/index.html
	grep -q 'id="joker.random"' docs/index.html
	grep -q 'id="joker.imaging"' docs/index.html
	grep -q 'id="joker.edn"' docs/index.html
	grep -q 'id="edn"' docs/index.html
	grep -q 'id="pods"' docs/index.html
	grep -q 'id="babashka.pods"' docs/index.html
	grep -q 'id="joker.transit"' docs/index.html
	grep -q 'id="joker.pdf"' docs/index.html
	grep -q 'id="joker.svg"' docs/index.html
	grep -q 'WebSocket upgrade extension' docs/joker.http.html
	grep -q 'SSE/chunked streaming extension' docs/joker.http.html
	grep -q 'id="alts!"' docs/joker.core.html
	grep -q 'id="timeout"' docs/joker.core.html
	grep -q 'id="future"' docs/joker.core.html
	grep -q 'id="promise"' docs/joker.core.html
	grep -q 'id="agent"' docs/joker.core.html
	grep -q 'id="pmap"' docs/joker.core.html
	grep -q 'id="pcalls"' docs/joker.core.html

parity: cli
	$(GO) run tests/clojure_parity.go -joker $(abspath $(CLI_BIN)) -out $(PARITY_OUT)

jank-subset: cli
	JOKER_BIN=$(abspath $(CLI_BIN)) tests/run_jank_subset.sh

audit-fast: tools test-repro vet staticcheck-sa lint vuln

audit: audit-fast race bench-sanity

# Raw profiling runs are disposed after analysis; durable conclusions/assets are excluded. Stop active jobs first.
clean-cache:
	@test "$(CLEAN_CONFIRM)" = go-joker || { echo 'Stop active jobs; use CLEAN_CONFIRM=go-joker. Retained evidence is excluded.' >&2; exit 1; }
	@for dir in "$(PROJECT_TMP_ROOT)/cache" "$(PROJECT_TMP_ROOT)/build"; do test ! -d "$dir" || chmod -R u+w "$dir"; done
	rm -rf -- "$(PROJECT_TMP_ROOT)/cache" "$(PROJECT_TMP_ROOT)/build"

project-paths:
	@printf '%s\n' "scratch=$(PROJECT_TMP_ROOT)" "go-cache=$(GOCACHE)" "go-modules=$(GOMODCACHE)" "disposable-profiles=$(PROFILE_ROOT)" "conclusions=$(PROFILE_CONCLUSIONS_ROOT)"


# Build/test/release entrypoints also used by portable CI.
.PHONY: toolchain-check deps browser-deps jit-generate arithmetic-docs-check interpreter-fixtures test-386 wasm-check profile-dense profile-dispose release-binary release-checksums release-assets-check ffi-binary-check public-module-check release-download release-attest release-status release-watch release-commit release-tag

toolchain-check:
	@actual=$$($(GO) version | awk '{print $$3}'); test "$$actual" = "$(GO_TOOLCHAIN)" || { echo "Expected $(GO_TOOLCHAIN), got $$actual" >&2; exit 1; }
	@grep -qx 'toolchain $(GO_TOOLCHAIN)' go.mod
	@for workflow in .github/workflows/*.yml; do if grep -q 'go-version:' "$$workflow"; then test -z "$$(grep 'go-version:' "$$workflow" | grep -v "'$${GOTOOLCHAIN#go}'")"; fi; done
	$(GO) version

deps: toolchain-check
	$(GO) mod download

browser-deps:
	bun install --frozen-lockfile
	bun x playwright install chromium

jit-generate: cli
	cd std && JOKER_STD_NAMESPACE=jit JOKER_STD_OS=linux $(CLI_BIN) generate-std.joke

arithmetic-docs-check:
	bun tools/codegen/sync-arithmetic-docs.ts --check

interpreter-fixtures: cli
	tools/scripts/linter-tests.sh
	tools/scripts/flag-tests.sh
	tools/scripts/eval-tests.sh
	tools/scripts/formatter-tests.sh

test-386:
	GOARCH=386 CGO_ENABLED=0 $(GO_TEST) ./core ./std/jit ./core/wasm -- -count=1 -timeout=10m

wasm-check: cli
	$(CLI_BIN) --wasm-engine=interpreter examples/wasm/native-sum.joke
	$(CLI_BIN) --wasm-engine=compiler examples/wasm/native-sum.joke
	$(CLI_BIN) compile --native --run examples/wasm/native-sum.joke -o $(PROJECT_TMP_ROOT)/build/native-sum
	$(PROJECT_TMP_ROOT)/build/native-sum --wasm-engine=interpreter
	$(GO_TEST) ./std/jit -- -run '^TestDenseNumericWASM$$' -count=1
	JOKER_WASM_ENGINE=interpreter $(GO_TEST) ./examples/graphics/sdl-wasm-fluid -- -count=1 -timeout=5m

profile-dense: export PROFILE_TESTS=1
profile-dense:
	$(GO_TEST) ./std/jit -- -run '^TestDenseNumericWASM$$' -bench '^BenchmarkDenseBufferKernel$$' -benchmem -benchtime=1s -count=6

profile-dispose:
	@test -n "$(PROFILE_RUN)" && test -n "$(PROFILE_NOTE)"
	scripts/dispose-profiles.sh "$(PROFILE_RUN)" "$(PROFILE_NOTE)"

release-binary: toolchain-check
	@mkdir -p $$(dirname "$(RELEASE_BINARY)")
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w" -o "$(RELEASE_BINARY)" ./cmd/joker

release-checksums:
	tests/generate_release_checksums.sh "$(RELEASE_ASSET_DIR)"

release-assets-check:
	tests/verify_release_assets.sh "$(RELEASE_ASSET_DIR)" "$(TAG)" "$(REVISION)"

ffi-binary-check:
	@test -n "$(FFI_BINARY)"
	tests/verify_ffi_binary.sh "$(FFI_BINARY)"

public-module-check: toolchain-check
	GOPROXY=https://proxy.golang.org tests/verify_release_module.sh "$(TAG)" "$(REVISION)"

release-download:
	@mkdir -p "$(RELEASE_ASSET_DIR)"
	gh release download "$(TAG)" --repo "$(GH_REPO)" --dir "$(RELEASE_ASSET_DIR)" --skip-existing
	$(MAKE) release-assets-check
	$(MAKE) ffi-binary-check FFI_BINARY="$(RELEASE_ASSET_DIR)/joker-linux-amd64"

release-attest:
	gh attestation verify "$(RELEASE_ASSET_DIR)/joker-linux-amd64" --repo "$(GH_REPO)"
	gh attestation verify "$(RELEASE_ASSET_DIR)/joker-linux-amd64" --repo "$(GH_REPO)" --predicate-type https://spdx.dev/Document/v2.3

release-status:
	gh run list --repo "$(GH_REPO)" --limit 5 --json databaseId,headSha,workflowName,status,conclusion,url
	gh release view "$(TAG)" --repo "$(GH_REPO)" --json url,tagName,isDraft,assets

release-watch:
	@test -n "$(RUN_ID)"
	gh run watch "$(RUN_ID)" --repo "$(GH_REPO)" --exit-status --interval 30

.PHONY: release-log
release-log:
	@test -n "$(RUN_ID)"
	gh run view "$(RUN_ID)" --repo "$(GH_REPO)" --log-failed

.PHONY: release-stage
release-stage:
	git config user.name "Rui Carmo"
	git config user.email "rui.carmo@gmail.com"
	git config --global user.name "Rui Carmo"
	git config --global user.email "rui.carmo@gmail.com"
	git diff --check
	git add AGENTS.md Makefile README.md go.mod .github/workflows .circleci/config.yml core/ir/frame_stack.go core/ir/frame_stack_test.go core/ir_call_dispatch_runtime.go core/int_range_runtime.go core/reducible_pipeline_runtime.go core/seq_ops_fast_runtime.go core/transducer_compat_runtime.go core/types/collections/seq.go core/runtime/version.go core/runtime_kernel.go core/runtime_kernel_contracts_test.go core/wasm_compile_runtime.go core/int_range_runtime.go core/bootstrap_gen_code.go core/a_generated_bootstrap_payloads.go core/gen/codegen/main.go core/gen/codegen/main_test.go core/types/public_names.go core/types/public_names_test.go docs/NOTEBOOKS.md docs/WASM_EXECUTION.md docs/RUNTIME_AUDIT_2026-11-03.md docs/API_STABILITY.md docs/index.html docs/joker.core.html docs/joker.test.html docs/RELEASE_NOTES_$(TAG).md docs/PUBLIC_TYPES_VALIDATION_2026-11-02.md tools/codegen/sync-public-types.ts benchmarks/core/runtime_audit_bench_test.go benchmarks/core/public_types_bench_test.go benchmarks/tool-script-eval

release-commit: release-stage
	git commit -m "Release $(TAG): fix reduction evaluation, identity and numeric contracts"

release-tag:
	@test -z "$$(git status --porcelain)"
	@test -z "$$(git tag -l '$(TAG)')"
	git tag -a "$(TAG)" -m "$(TAG): fix reduction evaluation, identity and numeric contracts"

# Eval 6-style fixed-fixture tool script generation (not a hot-loop benchmark).
QUICKJS_VERSION := 2026-06-04
QUICKJS_SHA256 := b376e839b322978313d929fd20663b11ba58b75df5a46c126dd19ea2fa70ad2a
QUICKJS_BIN := $(PROJECT_TMP_ROOT)/build/quickjs/qjs
export QUICKJS_BIN
.PHONY: quickjs eval-prompts eval-selftest eval-judge eval-quality
quickjs:
	@set -e; if test -x "$(QUICKJS_BIN)"; then exit 0; fi; \
	mkdir -p "$(PROJECT_TMP_ROOT)/cache/quickjs" "$(PROJECT_TMP_ROOT)/build/quickjs"; \
	archive="$(PROJECT_TMP_ROOT)/cache/quickjs/quickjs-$(QUICKJS_VERSION).tar.xz"; \
	curl --fail --location --silent --show-error https://bellard.org/quickjs/quickjs-$(QUICKJS_VERSION).tar.xz -o "$$archive"; \
	echo "$(QUICKJS_SHA256)  $$archive" | sha256sum --check; \
	tar -xJf "$$archive" -C "$(PROJECT_TMP_ROOT)/build/quickjs" --strip-components=1; \
	$(MAKE) -C "$(PROJECT_TMP_ROOT)/build/quickjs" -j2 qjs

eval-prompts:
	bun benchmarks/tool-script-eval/eval.ts prompts

eval-selftest: cli quickjs
	bun benchmarks/tool-script-eval/eval.ts selftest

eval-judge:
	bun benchmarks/tool-script-eval/eval.ts judge "$(EVAL_TASK)" "$(EVAL_LANGUAGE)" "$(EVAL_SOURCE)"

eval-quality: cli quickjs eval-environment
	bun benchmarks/tool-script-eval/eval.ts quality

.PHONY: eval-import
eval-import:
	bun benchmarks/tool-script-eval/eval.ts import

.PHONY: eval-drop-performance eval-publish
eval-drop-performance:
	rm -f benchmarks/tool-script-eval/results/results.json

eval-publish:
	gh gist create benchmarks/tool-script-eval/REPORT.md benchmarks/tool-script-eval/results/quality-data.json --desc "Joker vs QuickJS: generated tool-script quality evaluation (2026-11-02)"

.PHONY: eval-environment
eval-environment:
	@mkdir -p benchmarks/tool-script-eval/results
	@JOKER_VERSION="$$($(CLI_BIN) --version 2>&1)" GO_VERSION="$$($(GO) version)" QUICKJS_VERSION="$$($(QUICKJS_BIN) --help 2>&1 | head -1)" SOURCE_REVISION="$$(git rev-parse HEAD)" bun -e 'console.log(JSON.stringify({joker:process.env.JOKER_VERSION,go:process.env.GO_VERSION,quickjs:process.env.QUICKJS_VERSION,source_revision:process.env.SOURCE_REVISION,runtime_source_changed:false,host:process.platform+"/"+process.arch},null,2))' > benchmarks/tool-script-eval/results/environment.json

.PHONY: eval-report-data
eval-report-data:
	bun benchmarks/tool-script-eval/report.ts

.PHONY: eval-report-check eval-gist-check eval-clean
eval-report-check:
	bun benchmarks/tool-script-eval/check-report.ts
	git diff --check

eval-gist-check:
	@test -n "$(GIST_ID)"
	gh api "gists/$(GIST_ID)" | bun benchmarks/tool-script-eval/check-report.ts --gist

eval-clean:
	@test "$(QUICKJS_BIN)" = "$(PROJECT_TMP_ROOT)/build/quickjs/qjs"
	rm -rf -- "$(PROJECT_TMP_ROOT)/build/quickjs"
	rm -f -- "$(PROJECT_TMP_ROOT)/cache/quickjs/quickjs-$(QUICKJS_VERSION).tar.xz" "$(PROJECT_TMP_ROOT)/logs/tool-eval-selftest.log"
	@rmdir "$(PROJECT_TMP_ROOT)/runs/tool-script-eval" 2>/dev/null || true


.PHONY: public-types-generate public-types-check public-types-test format-public-types
public-types-generate:
	bun tools/codegen/sync-public-types.ts

public-types-check:
	bun tools/codegen/sync-public-types.ts --check

public-types-test:
	$(GO_TEST) ./core ./core/types -- -run 'TestPublicType' -count=1 -timeout=120s

format-public-types:
	gofmt -w core/int_range_runtime.go benchmarks/core/public_types_bench_test.go core/wasm_compile_runtime.go core/gen/codegen/main_test.go core/runtime_kernel.go core/bootstrap_gen_code.go core/gen/codegen/main.go core/runtime_kernel_contracts_test.go core/types/public_names.go core/types/public_names_test.go

.PHONY: public-types-generator-test
public-types-generator-test:
	$(GO_TEST) ./core/gen/codegen -- -tags gen_code -run 'TestCoreTypeString|TestBootstrapNativeVarMetadata|TestPublicTypeGeneratorMetadata' -count=1

.PHONY: profile-public-types public-type-cli-smoke
profile-public-types: export PROFILE_TESTS=1
profile-public-types:
	$(GO_TEST) ./benchmarks/core -- -run '^$$' -bench '^BenchmarkPublicType' -benchmem -benchtime=500ms -count=6

.PHONY: runtime-audit-test runtime-audit-format profile-runtime-audit release-cross-build-check
# Disposable validation binaries; published assets use RELEASE_ASSET_DIR instead.
release-cross-build-check:
	@set -e; for os in linux darwin windows; do for arch in amd64 arm64; do \
		$(MAKE) release-binary GOOS=$$os GOARCH=$$arch RELEASE_BINARY="$(PROJECT_TMP_ROOT)/build/cross-check/joker-$$os-$$arch"; \
	done; done

profile-runtime-audit: export PROFILE_TESTS=1
profile-runtime-audit:
	$(GO_TEST) ./benchmarks/core -- -run '^$$' -bench '^BenchmarkRuntimeAudit$$' -benchmem -benchtime=300ms -count=6

runtime-audit-test:
	$(GO_TEST) ./core ./core/ir -- -run 'TestFrameStack|TestRuntimeAudit|TestCollectionReduceShortcut|TestPublicType|TestIntRangeFastReduceContracts' -count=1 -timeout=120s

runtime-audit-format:
	gofmt -w core/ir/frame_stack.go core/ir/frame_stack_test.go benchmarks/core/runtime_audit_bench_test.go core/runtime_kernel.go core/runtime_kernel_contracts_test.go core/int_range_runtime.go core/reducible_pipeline_runtime.go core/seq_ops_fast_runtime.go core/transducer_compat_runtime.go core/types/collections/seq.go

public-type-cli-smoke: cli
	$(CLI_BIN) -e '(println (and (identical? Error coretypes.Error) (identical? Int coretypes.Int) (= (type 42) Int))) (println (try (throw (ex-info "smoke" {})) (catch Error e :caught)))'
	EVAL_SANDBOX=reviewed-local $(MAKE) eval-judge EVAL_TASK=rollback EVAL_LANGUAGE=joker EVAL_SOURCE=benchmarks/tool-script-eval/samples/rollback.joker.a1.joke
