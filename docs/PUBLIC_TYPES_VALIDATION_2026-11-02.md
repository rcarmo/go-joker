# Public type restoration: v42.12.5

## Scope and compatibility

The explicit `core/types/public_names.go` table restores short Joker type symbols while retaining qualified implementation-name aliases to identical `*Type` objects. It covers every non-nil bootstrap TYPE field and rejects ambiguous aliases before modifying the registry. Canonical display and metadata names are short; reflection, pointer identity and hashes are preserved. No automatic Go-package-prefix stripping or new namespace Vars are introduced.

Regression tests failed before installing the checked bootstrap hook, then passed with it. Coverage includes every table entry/alias, metadata, short/qualified type hints and catch clauses, local and namespace shadowing, type-first `ns-resolve`, collision atomicity and exclusion of internal types. Normal and `gen_code` generator tests pass; the latter also checks metadata. Generator mapping now matches exact pointer/slice type names rather than truncating names such as `ArrayMapSeq` to `ArrayMap`.

The narrow `make public-types-generate` synchroniser inserts the hook into the committed bootstrap; `make public-types-check` verifies its placement and uniqueness. Full bootstrap regeneration still has separate serialization/collection limitations and was not claimed or used as a passing gate.

## Correctness experiment

On the old v42.12.4 binary, `Error`, `Int`, `Double`, `Seq` and `Vector` did not all resolve, while qualified forms were inconsistent. With the repair, `(catch Error e ...)` works and aliases are identical. Running the original unedited generated rollback script against the repaired CLI passed the primary fixture, returned `{"ok":false,"rolledBack":["b","a"]}`, and matched all seven ordered tool calls. This is post-fix verification; the published v42.12.4 Joker/QuickJS quality scores remain unchanged.

## Profiling and tuning

Measurements used Go 1.27.3, Linux amd64, Intel Core i7-12700 (six visible CPUs), the dirty v42.12.5 candidate, Makefile profile targets and six 500ms samples per workload. CPU cumulative, alloc_space and alloc_objects were inspected. Raw profiles, matching binaries and disposable run data were removed after comparison; concise conclusions remain.

The material CPU outlier was `findFnVarName`: 33.90% cumulative CPU in the baseline workload. The evaluator checked whether every function was `reduce` before checking whether its arity could use the collection shortcut. Anonymous functions therefore scanned namespace Vars even for ineligible arities. Checking arity first preserves the original reduce lookup and behaviour for two/three-argument calls while avoiding those irrelevant scans.

| Equivalent workload | Before median | After median | Change | Allocation contract |
|---|---:|---:|---:|---|
| Anonymous one-argument call | 6430.5 ns/op | 414.1 ns/op | -93.56% | 112 B/op, 2 allocations/op unchanged |
| Read/parse typed catch function | 43.58 us/op | 23.21 us/op | -46.74% | 13680 B/op, 341 allocations/op unchanged |
| Ordinary named one-argument call | about 351 ns/op | about 351 ns/op | no significant change, p=0.390 | 16 B/op, 1 allocation/op unchanged |
| Public/alias registry lookup | 4.992 ns/op | 4.311 ns/op | secondary/noise-sensitive | 0 B/op, 0 allocations/op |

The first benchmark regression comparison passed. These results apply to the measured paths, not all Joker programs.

### Final identity guard

Reviewing the full race profile exposed a remaining namespace-scan outlier in eligible multi-argument calls (55.38% cumulative CPU in the fluid test profile). A regression also proved that name-based detection bypassed a user function named `reduce`: a function returning 99 incorrectly returned the collection sum, 6. The final guard captures the original built-in function object once during bootstrap. Only that object receives the collection shortcut; user functions run their bodies, and saved aliases of the built-in still work. The `gen_code` path safely uses ordinary evaluation if the built-in is not yet present.

Six equivalent 500ms samples before/after this final change measured two-argument anonymous calls at 7926.5 → 443.5 ns/op (-94.41%) and three-argument calls at 17.954 → 2.506 us/op (-86.04%). Allocation metrics stayed at 128 B/2 allocations and 1656 B/51 allocations respectively; all other matched workloads also retained their allocation counts/bytes. Baseline timings were noisy (24–38% ranges); the policy skipped noisy timing rows rather than relaxing thresholds, and found no stable regression. Do not infer a universal runtime speedup.

The final CPU profile no longer listed namespace-name scanning among leading chains. Dispatch/native-binding correctness checks remained 20.25% cumulative CPU; reader/AST construction and evaluator argument storage remained the main allocation costs. Aggregate allocation totals increased with the higher benchmark iteration counts, not per-operation allocations. CPU, alloc_space and alloc_objects were reviewed before disposing both runs. The final correctness regression and full release gates were rerun after this change.

## Release verification

Passed on Go 1.27.3: `make pretag-check` with `PRETAG_BROWSER_SMOKE=1` (including full tests/vet, docs and eight-cell browser smoke), profiled `make race`, `make test-386`, `make ffi-check`, `make wasm-check`, `make dist`, and public-type/generator/report checks. Short/empty CPU captures in smoke packages provide no CPU attribution; the longer matched benchmarks supply performance evidence. Native execution qualification is Linux amd64, plus 386 test execution; other platform builds do not establish native execution coverage. The final profile review covered 120 package reports; 96 short CPU captures had no samples. Core test allocation volume was dominated by the structural source-regex guard scanning the generated bootstrap (`regexp.bitState.reset`, 90.46% of allocated bytes), not a product-runtime workload. Its source was inspected; no test or correctness gate was weakened. The longer fluid profile attributed 45.15% of CPU to external compiled code and 35.19% cumulative to evaluation; interpreter-oracle frame/argument allocations remain expected costs. Publication additionally requires checksum/SBOM/provenance/public-module verification.
