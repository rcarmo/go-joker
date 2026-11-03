# Runtime audit: v42.12.6

The audit began from clean v42.12.5 (`c980f702`). Regressions demonstrated duplicated operand effects, reversed mapper construction order, same-name callable substitution, unchecked reduction overflow, transducer stopping errors and stale native arithmetic after primitive rebinding. The original public-type aliases remain unchanged.

## Correctness changes

- Collection-reduce misses reuse their evaluated operands. Fusion preflight is effect-free and accepts only direct, verified pure intrinsic functions and supported operands. Effectful constructors, arbitrary callbacks and unsupported shapes use ordinary collection evaluation. A direct pure square/even/range pipeline is explicitly tested to remain fused.
- Original callable values and dependency bindings replace namespace-name guesses and the retaining user-function name cache. Host procedures with forged primitive names do not get intrinsic behaviour. Runtime-installed map/filter/take/range wrappers are registered separately from user assignments.
- Checked arithmetic promotes at the overflowing operation and continues with the current accumulator. It does not restart callbacks or consumed inputs. Unchecked operators retain their separate contract. Map-building reductions reject use of a Map accumulator as a synthetic integer, and catch only the known native-integer-overflow sentinel before continuing ordinary reduction from the current state.
- Range counts use unsigned distance/stride arithmetic. Counts exceeding maximum Int raise a language error. Shared advancement stops at the exclusive endpoint on signed overflow. Boundary, negative, MinInt-step, empty and zero-step user-range cases run without allocating extreme collections.
- Take counters belong to individual transducer stages. A final consumed input stops the pipeline even if a downstream predicate rejects it. Completion runs once and propagates its error/data. Non-Int predicate arguments use the original even? implementation.
- Cached native recursion and IR/WASM function dispatch check low-level primitive rebinding as well as the high-level wrappers. Dependency checks are placed after eligibility/failed-cache checks so ineligible user callbacks do not repeatedly pay for them.
- IR frame-stack pools include the generic element type in their key. Alternating typed/boxed frames with the same slot count cannot cross-pollinate. ChunkedCons implements the reduction protocol of its advertised lazy-sequence language type.

Tests cover exact ordered effects, error paths, saved aliases, host procedure identity, rebinding, BigInt promotion, empty and early-exit paths, repeated transducer reuse, and amd64/386 boundaries. The cached-recursion regression failed with a stale result, then exposed the typed/boxed pool panic during deoptimisation; both now pass. Independent bounded review found effectful let-wrapped mapper construction and zero-take demand gaps; those findings were addressed. The review did not provide a universal runtime sign-off.

## Existing demand, cancellation and ownership limits

Eduction and two-argument sequence remain eagerly materialised. Counter tests establish construction-time effects, cached repeated traversal and construction-time errors. One-argument sequence retains its non-forcing contract. Unbounded input requires a terminating transducer.

Eval, TryEval and Callable.Call have no cancellable invocation context. Notebook request abort suppresses the eventual save/response path but does not stop synchronous computation or undo its effects. Kernel background contexts therefore remain unchanged. Adding execution cancellation requires a separate invocation/module-lifetime design.

WasmBuffer.Values returns borrowed mutable storage. The host must use it exclusively while kernels/Get/Set are quiescent. Existing trap copy-back, alias deduplication, stable lock ordering and no-replay tests remain required.

## Profiling and tuning

Go 1.27.3, Linux amd64, Intel Core i7-12700, six visible CPUs; six matched 300ms samples per workload. Every benchmark checks its value/type before timing. CPU cumulative, alloc_space and alloc_objects were inspected. The first correctness-preserving implementation boxed every range arithmetic step. Tuning keeps the machine accumulator until overflow, avoids redundant dependency checks, and avoids numeric-interface boxing for non-overflowing squares.

| Workload | First safe median | Tuned median | Time change | Allocations before → after |
|---|---:|---:|---:|---:|
| Reduce 1,000 range integers | 60.543 us | 2.901 us | -95.21% | 3448 → 8; 27704 → 184 B |
| Pure square/even pipeline | 52.36 us | 24.46 us | -53.29% | 3481 → 1752; 28488 → 14656 B |
| 100-element effectful mapper | 320.6 us | 336.3 us | +4.91% | 7024 unchanged; 215152 B unchanged |
| Stateful transducer | 58.58 us | 55.07 us | -5.99% | 1005 → 921; 21864 → 21192 B |

The matched safe-to-tuned regression check passed. Range timing was noisy (44% range), so the policy skipped its timing row; its allocation reductions were stable. The small effectful-mapper regression buys primitive-rebinding/deoptimisation correctness and accompanies larger verified improvements in the other paths. Remaining allocation chains are ordinary lazy callback frames, boxed values and argument storage; they preserve demand and isolation contracts. Further callback optimisation must compare construction order, chunk demand, exceptions and early exit against the ordinary path before timing.

For transparency, v42.12.5 medians on the same input programs were 0.408, 17.50, 123.99 and 26.85 us respectively, with 3/1734/3103/712 allocations. Those paths lacked the corrected overflow, identity, construction-order and stopping contracts. The patch is slower than those unsafe shortcuts on these normal inputs; it is not a general speed release. The safe-to-tuned measurements describe the optimisation increment, not a speedup over v42.12.5. Retain these numerical costs when choosing future optimisations.

Raw captures, matching test binaries, temporary baseline worktree and disposable comparison logs are removed after use; concise conclusions remain. Aggregate profile allocation totals depend on iteration counts and are not per-operation comparisons.

## Release verification

Passed on the final runtime sources with Go 1.27.3:

- `PRETAG_BROWSER_SMOKE=1 make pretag-check`: full suite, vet, public-type/generator and release guards, docs parity, examples, external module consumer and eight-cell browser smoke.
- `PROFILE_TESTS=1 make race test-386 ffi-check wasm-check release-cross-build-check`: race suites, native Linux/386 tests, no-cgo FFI, interpreter/compiler WASM and Linux/Darwin/Windows amd64/arm64 cross-builds.

The first full-suite run also exposed missing canonical registration for the later standard-library map/filter/take wrappers. Registration and a direct optimisation-selection regression were added; full core and pretag reruns passed. Full-gate/platform profiles supplied 127 package captures; 93 short CPU captures were empty and are not CPU performance evidence. The longer representative benchmarks supply attribution. Broad-suite CPU is dominated by the existing CLBG/fluid interpreted test workloads and goroutine-isolation lookups; allocation chains include ordinary Fn/AST frames, stable arguments and boxed values. These test-driver totals are not normalised speed comparisons. No isolation or callback contracts were weakened.

Publication additionally requires clean reviewed commits, immutable tag verification, CI/release success, all six binaries/six SBOMs/checksum manifest, build and SPDX attestations, and the public Go module at the exact tag revision. Cross-builds do not establish native Darwin/Windows/arm64 execution coverage. Full bootstrap regeneration retains the separately documented v42.12.5 limitations.
