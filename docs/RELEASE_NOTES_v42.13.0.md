# Release Notes - v42.13.0

This minor release speeds up integer reductions and pure sequence pipelines, and fixes errors in recursive evaluation, linting and formatting.

- Eligible unit-stride integer ranges and pure intrinsic pipelines use unboxed loops. Short calls to eligible functions reuse local frames. A private integer-only path speeds up eligible recursive `letfn` calls without changing ordinary IR caches or dispatch.
- Named functions handle explicit `recur` without exposing internal markers, and closures retain the bindings from the iteration in which they were created. Concurrent recursive `pcalls` no longer writes shared tail-call state.
- Division by zero can be caught by Joker code without retrying IR execution. Empty maps no longer compare equal to nil. `joker.math/precision` reports integer and double precision while retaining its BigInt return value.
- Lint diagnostics retain macro and reader locations, and type checks handle variadic calls. The formatter preserves empty lists and indexed anonymous arguments without changing the values seen by normal reads or syntax quote.
- `joker.pprint/print-table` aligns cells containing OSC 8 hyperlinks. The executable bundles the current pprint source as a fallback because the full bootstrap generator still cannot regenerate the extracted string-pool payload.

The [December benchmark report](BENCHMARK_RESULTS_2026-12-01.md) records 97 Go benchmark scenarios and four output-validated comparison ports. In the pinned 12-workload repeat against v42.12.6, the geometric means were 46.38% lower for time per operation, 54.86% lower for bytes per operation and 57.16% lower for allocations per operation.

The public Go module and CLI paths remain under `github.com/rcarmo/go-joker/v42`. Release builds use Go 1.27.3 and the default no-cgo FFI backend.
