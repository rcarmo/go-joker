## Joker vs QuickJS: generated tool-script quality

**2 November 2026.** On ten paired tool-script tasks, `github-copilot/gpt-6.1-sol` produced working QuickJS JavaScript for **10/10** tasks and working Joker for **9/10**, on the first attempt. Two error-guided repairs did not recover Joker's remaining task. Its failure was an exception-type name that the evaluated Joker build does not expose under the name used in its own documentation.

This is a small local adaptation of [badlogic's Eval 6 harness][original]. It evaluates generated-code correctness and tool use. Performance is excluded.

## Results

| Quality measure | QuickJS JavaScript | Joker |
|---|---:|---:|
| First attempt passes the primary fixture | 10/10 | 9/10 |
| Primary fixture passes within three total attempts | 10/10 | 9/10 |
| Final script passes all three fixtures for its task | 10/10 | 9/10 |
| Final-script fixture checks passed | 30/30 | 27/30 |
| Additional repair generations | 0 | 2 |
| Tasks recovered by repair | None needed | 0/1 |

There were **20 initial generations and two repair generations**. Each task had one primary fixture and two additional held-out fixture sets. The 30 checks per language reuse ten scripts; they are not 30 independent generated samples. Joker's three failed checks all came from the same script failing to parse.

| Task | Behaviour checked | QuickJS | Joker |
|---|---|---|---|
| Pagination | Fetch every page, including empty intermediate pages; filter, deduplicate and sort IDs | 3/3 | 3/3 |
| Customer join | Aggregate paid orders; fetch each paid customer once in encounter order | 3/3 | 3/3 |
| Metrics aggregation | Group services; distinguish null from zero; count failures and calculate means | 3/3 | 3/3 |
| Ordered side effects | Filter jobs before deduplication; enqueue eligible IDs once, in order | 3/3 | 3/3 |
| Bounded retries | Retry only transient statuses; stop on permanent failure; stop after three attempts | 3/3 | 3/3 |
| Dependent calls | Fetch status, then immediately deploy ready targets with the returned token | 3/3 | 3/3 |
| Budget selection | Risk/ID ordering, skipping unaffordable candidates, zero-cost approvals | 3/3 | 3/3 |
| Dependency graph | Lexicographically smallest currently-ready node; cycle detection | 3/3 | 3/3 |
| Structural patches | Allowed fields; final-state changes; missing vs null; false/zero/empty values | 3/3 | 3/3 |
| Rollback | Reverse creation-order deletion; preserve existing resources; handle create/configure failures | 3/3 | 0/3 |

Every passing check required both the expected returned JSON value and the expected ordered tool-call trace. Correct-looking output with missing, duplicated, reordered or incorrect calls failed. Object key order was ignored; array order, JSON types, missing keys and numeric values were checked exactly. The numeric fixtures use exactly representable results.

## The rollback failure

The model's original Joker script separated tool execution from rollback and tracked successfully created resources correctly, but used:

```clojure
(catch Error e false)
```

The runtime rejected the script before any task calls. Repairs received the original task, previous script and the reported error, without a suggested correction:

| Attempt | Generated catch form | Result |
|---|---|---|
| 1 | `(catch Error e false)` | `Parse error: Unable to resolve symbol: Error` |
| 2 | `(catch Exception e false)` | `Parse error: Unable to resolve symbol: Exception` |
| 3 | `(catch e false)` | `Parse error: Unable to resolve symbol: e` |

After scoring was complete, a separate diagnostic changed **only** `Error` in attempt 1 to `coretypes.Error`. That script passed the primary rollback fixture, including all seven expected calls and the returned `{"ok":false,"rolledBack":["b","a"]}`. This human correction is unscored and was not tested against the other two rollback fixtures.

A runtime probe returned `nil` for `(ns-resolve *ns* 'Error)` and `coretypes.Error` for `(ns-resolve *ns* 'coretypes.Error)`. Both [`docs/DEVELOPER.md`][developer] and [`tests/eval/load-file/input.joke`][catch-example] use the unqualified `Error` spelling. The parser requires a resolvable type followed by a binding symbol.

This exposes a documentation/default-type-name mismatch in this build. The model also failed to recover from it using the error messages alone. The scored result stays at 9/10; the diagnostic does not establish a general rollback-algorithm failure or justify granting an extra attempt.

## How the evaluation ran

The original gist evaluates six models across Pico, QuickJS and djs using private `~/pico/evals` prompts, runners and fixtures. Those fixtures were unavailable here. This run uses **ten newly authored tasks, one available model, Joker and Bellard QuickJS**, so its scores cannot be compared directly with the original evaluation.

Each initial generation used a fresh delegate context with `github-copilot/gpt-6.1-sol`, the same generation system instruction and a language-specific API preamble. The response was requested as a single `{"script":"..."}` object. No generation tool calls were observed. A read-only tool profile was available, so absence of tool use was instructed and observed rather than enforced by removing every capability.

The first six task pairs received inline prompts; the last four received the same prompt format as attached text. Both languages used the same delivery method within each pair. The delegate used its provider-default reasoning configuration; this run did not reproduce the original harness's explicit medium setting or native structured-output enforcement.

Joker received a short dialect preamble: string-keyed tool data, `nil` for JSON null, truthy zero/empty collections, no JVM interop, and a synchronous `call-tool` function. QuickJS received the corresponding synchronous `callTool` API. Both defined a `main` entrypoint and were prohibited from filesystem/network operations. No expected values or fixture contents were given to the generating model.

The primary fixture determined repair eligibility. Parse/name-resolution or script runtime errors could receive another generation, up to three total attempts. A completed script with an incorrect result or tool trace received no repair. Held-out fixture outcomes were not fed back to the model. The only repairs in this run were Joker's two parse-error repairs above.

The six-task pilot passed for both languages. Four harder task pairs and additional held-out fixture sets were then added; this was an exploratory expansion, not a pre-registered study. All generated scripts were preserved unchanged.

## Runtime and judge checks

| Component | Evaluated version |
|---|---|
| Joker | v42.12.4, source revision `239f297d2f493e8ac7121fbda0298b2c77d17e61` |
| Go used to build Joker | go1.27.3, Linux amd64 |
| QuickJS | Bellard 2026-06-04, Linux x64 |
| Generation model | `github-copilot/gpt-6.1-sol` |

Joker's runtime source was not modified for this experiment. Build, judge, self-test and reporting commands used Makefile targets. Tool results were deterministic stubs; no real orders, deployments or other external systems were contacted.

An independent delegate review found an array/object comparison defect, overly broad numeric tolerance and an overbroad JavaScript mutation guard. The judge was corrected to reject array/object substitutions, require exact numeric values for these fixtures, and check mutation of `current` rather than the whole patch-tool response. Frozen scripts were re-evaluated, and the scores did not change. Self-tests cover those cases, missing/null distinctions, wrong answers, parse errors and thrown tool errors in both runtimes. The review used the same available model and is not cross-model validation.

Namespace isolation was unavailable: Bubblewrap failed on this host. Generated scripts were reviewed before local execution under CPU, wall-time and open-file-descriptor limits, with additional QuickJS memory/stack limits. This was not sandboxed execution of arbitrary untrusted code, and sandbox security was not evaluated.

## Limits and next experiment

One model and one initial generation per task/language pair are insufficient to estimate a reliable success probability or establish broad language superiority. The JSON-shaped task notation is also closer to JavaScript, although Joker received explicit translation guidance. Source neatness, maintainability and algorithmic complexity were not numerically graded.

Coverage is bounded. The retry fixtures do not test success on attempts one and two, and the budget fixtures do not expose every tie-breaking error through different approvals. The fixture checks are correlated, and a passing script is not proven correct for all inputs.

The useful follow-up is to reconcile Joker's documented exception spelling with the actual runtime, then run a separately labelled experiment with an explicit supported-type preamble, repeated generations and more models. That would distinguish API-discovery friction from error-handling logic without retroactively changing this score.

The accompanying `quality-data.json` contains exact prompts, task fixtures, held-out variants, generated scripts, per-attempt failures and final check results. It contains no timing or memory comparison.

[original]: https://gist.github.com/badlogic/63108011163dce60185120cca34b92b6/8762cb88e4b5cc977a6ec6d044b6b79ddc90cad7
[developer]: https://github.com/rcarmo/go-joker/blob/239f297d2f493e8ac7121fbda0298b2c77d17e61/docs/DEVELOPER.md
[catch-example]: https://github.com/rcarmo/go-joker/blob/239f297d2f493e8ac7121fbda0298b2c77d17e61/tests/eval/load-file/input.joke
