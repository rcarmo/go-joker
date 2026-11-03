# Release Notes - v42.12.6

This patch fixes evaluation, identity and numeric contracts in reduction and transducer optimisations.

- Reduction fallback reuses evaluated operands. Mapper, predicate, range and take construction retain ordinary left-to-right evaluation and exactly-once effects. AST fusion is limited to verified pure intrinsic pipelines; user callbacks keep ordinary lazy-collection demand.
- Optimisations recognise original function/procedure identities and live primitive dependencies. Same-name user functions, host procedures, aliases and primitive rebinding cannot substitute unrelated arithmetic. Cached native/IR/WASM function dispatch deoptimises when relevant core bindings change.
- Checked sums, products and squares promote overflow to BigInt. Range counting and advancement cannot wrap into another iteration. Map-building reductions retain accumulator values and resume from the current accumulator after checked overflow.
- Each transducer take stage has independent state and stops at the correct input. Completion exceptions propagate, completion runs once, and even? intrinsics preserve predicate errors for other input types.
- Typed and boxed IR frame-stack pools are separated by element type as well as slot count, preventing a panic when execution deoptimises between them. Realised chunked lazy sequences implement their advertised reduction protocol.

Eduction and two-argument sequence remain eagerly materialised. One-argument sequence keeps its non-forcing behaviour. Notebook request cancellation does not interrupt synchronous evaluation, and WasmBuffer.Values returns a borrowed mutable view requiring exclusive host access. These existing limits are now explicit in the documentation and regression coverage.

See [runtime audit and validation](RUNTIME_AUDIT_2026-11-03.md) for scope, profiling, performance costs and qualification. The v42.12.5 public-type aliases remain unchanged. Builds use Go 1.27.3 and the no-cgo release backend.
