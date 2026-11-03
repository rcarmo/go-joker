# Release Notes - v42.12.5

This patch restores public Joker type names that leaked Go package prefixes during the runtime package extraction. `Error`, `Int`, `Double`, `Seq`, `Vector` and the other explicitly registered built-in types resolve without implementation-package prefixes.

## Type compatibility

Existing qualified spellings remain aliases to the same type objects. Type identity, hashes and reflection are unchanged; display names and metadata use the short public names. Alias installation detects collisions before changing the registry. Ordinary local/Var shadowing and the existing type-first `ns-resolve` behaviour are preserved.

`(catch Error e ...)` and supported public type hints work again. The checked bootstrap synchroniser installs the explicit mapping without regenerating unrelated executable payloads. Generator tests also cover exact moved-type matching and metadata construction; full bootstrap generation still has the separate documented limitations.

## Reduction dispatch

The collection shortcut now recognises the original built-in `reduce` by identity rather than a namespace-name scan. This prevents user functions also named `reduce` from being bypassed and removes repeated namespace scans from anonymous calls. Saved aliases of the original built-in remain supported. Matched benchmarks showed large improvements on the affected calls with unchanged per-operation allocation counts; see the validation note for workload and noise limitations.

## Verification and toolchain

Builds use the latest stable Go 1.27.3 through Makefile targets, with matching module and CI pins. Regression coverage checks the complete public type table, aliases, metadata, hints, catch forms, identity and collision rejection. See [the validation note](PUBLIC_TYPES_VALIDATION_2026-11-02.md) for profiling and release checks.

The local Joker/QuickJS generated-code quality benchmark and its published report are included under `benchmarks/tool-script-eval`. The original v42.12.4 scores remain frozen. Running the original rollback script against the repaired runtime is a separate regression check, not a retroactive score change.
