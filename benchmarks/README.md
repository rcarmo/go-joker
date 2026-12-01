# Joker Benchmarks

## CLBG Benchmarks (Computer Language Benchmarks Game)

13 CLBG benchmarks adapted from the [Benchmarks Game](https://benchmarksgame-team.pages.debian.net/benchmarksgame/), plus 2 additional runtime micro-workloads (`map_update_loop`, `word_frequency`). Scaled down for benchmark harness practicality.

### Validated comparison tables (2026-12-01)

The snapshot ran on 13th Gen Intel(R) Core(TM) i5-1340P with Go 1.27.3. Each direct comparison ran on CPUs 0 and 1 in five interleaved rounds. Joker cells use medians of ten 250 ms samples. Each other cell shows the median of five process means (five iterations per process). All four ports passed checksum validation. Times are milliseconds per operation.

| Benchmark | Joker | Python | Bun/JSC | Goja | let-go | Winner |
|---|---:|---:|---:|---:|---:|---|
| arithmetic-loop | 0.5294075ms | 3.678627ms | 0.287558ms | 11.703419ms | 9.466406ms | Bun/JSC |
| recursive-fib | 46.239642ms | 10.14793ms | 1.185478ms | 45.186586ms | 28.708244ms | Bun/JSC |
| tail-recursive-sum | 0.097524ms | 2.806223ms | 0.259548ms | 7.500737ms | 5.48603ms | Joker |
| spectral-norm | 0.1101805ms | 9.107347ms | 0.997835ms | 40.321913ms | 31.285088ms | Joker |
| binary-trees | 5.215306ms | 19.981055ms | 4.121116ms | 158.015088ms | 100.998096ms | Bun/JSC |
| nbody | 0.005211ms | 0.354385ms | 0.246452ms | 2.967702ms | 1.914784ms | Joker |
| fannkuch | 0.159439ms | 5.066786ms | 0.628781ms | 17.687315ms | 15.53329ms | Joker |
| mandelbrot | 0.089865ms | 2.321348ms | 0.619454ms | 19.664765ms | 9.1201ms | Joker |
| fasta | 0.4164575ms | 0.060524ms | 0.068548ms | 0.252092ms | 0.133422ms | Python |
| pidigits | 1.4690565ms | 0.060735ms | 0.123993ms | 0.225342ms | 0.303135ms | Python |
| knucleotide | 0.0234ms | 0.039724ms | 0.172084ms | 0.252216ms | 0.53442ms | Joker |
| reverse-complement | 0.0005019ms | 0.011486ms | 0.037861ms | 0.061248ms | 0.161988ms | Joker |
| regex-redux | 0.1064345ms | 0.111915ms | 0.041443ms | 0.081594ms | 0.070673ms | Bun/JSC |
| map-update-loop | 0.001737ms | 0.223847ms | 0.247949ms | 1.114977ms | 3.498461ms | Joker |
| word-frequency | 0.8204285ms | 0.410279ms | 0.207822ms | 0.998994ms | 23.736372ms | Bun/JSC |

Workload wins: Joker **8/15**, Python **2/15**, Bun/JSC **5/15**. In the separate mirrored let-go suite, go-joker won 3/7 (fib, loop-recur, reduce). The direct table selects some native helpers; it does not identify a WASM tier.

See [all 97 Go scenarios](results/2026-12-01/go-summary.md), [comparison inputs and outputs](results/2026-12-01/), and [the previous snapshot](history/2026-09-06/). The corrected integer-quotient pidigits benchmark returns 129; the pre-correction historical timings are not comparable.

## Parallel benchmark variants

The portable Binary Trees variants ran on the same host with `-cpu=2`. Each row is the median of ten samples.

| Variant | ms/op | B/op | Allocations/op |
|---|---:|---:|---:|
| `CLBGBinaryTrees` | 347.055745 | 38184976 | 1275902 |
| `CLBGBinaryTreesParallel` | 178.153107 | 38218696 | 1276423 |

The parallel variant uses `pmap` over independent depths. These figures are separate from the single-threaded source used in the main comparison.

## Parser benchmarks

Median microseconds per operation on the current host. The Joker-source and Go-backed implementations use the corresponding repository input sizes. HTML measures entity decoding. There is no Go-backed XML benchmark in this suite.

| Parser | Joker source (µs/op) | Go-backed (µs/op) |
|---|---:|---:|
| JSON small | 937.64 | 4.9315 |
| JSON medium | 4212.031 | 21.28 |
| XML small | 1279.339 | — |
| XML medium | 6045.584 | — |
| YAML small | 578.416 | 8.7405 |
| YAML medium | 1928.6215 | 19.3785 |
| HTML small | 347.881 | 0.15065 |
| HTML medium | 1877.416 | 0.7277 |

The [earlier cross-language parser figures](history/2026-09-06/legacy-parser-and-parallel.md) remain historical; the current repository has no matching Python or Bun parser harness.

## Historical profile audit

A full benchmark/profile pass was recorded in [`docs/BENCHMARK_PROFILE_2026-05-12.md`](../docs/BENCHMARK_PROFILE_2026-05-12.md). The main finding is that portable/interpreted CLBG shapes are dominated by allocation churn and Go GC scanning; best-Joker/native-shaped variants remain low-allocation and fast. Near-term optimization should prioritize repeated IR compile/envelope allocation and IR frame-stack allocation over opcode-level micro-optimizations.

## Running Benchmarks

```bash
# CLBG + eval benchmarks
python3 benchmarks/run_benchmarks.py --runs 5 --bench 'BenchmarkCLBG|BenchmarkEval' --benchtime 5x

# Parser benchmarks
go test ./benchmarks/core -bench 'BenchmarkParse|BenchmarkDecode' -benchmem -benchtime 100x

# Native parser benchmarks
go test ./std/json ./std/yaml ./std/html -bench 'BenchmarkNative' -benchmem

# JIT namespace benchmarks
go test ./std/jit -bench 'BenchmarkJIT' -benchmem
```

### Cross-language reimplementations

The `cross_lang_bench.{py,js,clj}` files are self-contained ports of the same
15 workloads in different runtimes. Each prints `name | avg ms/op | result`
for 5 iterations. The output payload is part of the contract: `make compare-bench`
validates every reported `result` before using timings so table/chart updates cannot
silently compare different computations.

For reproducible direct comparison, use the `benchmarks/compare` sub-project:

```bash
make compare-bench
# validates python/bun-or-node/goja/let-go result payloads when those runtimes run
# cleans stale comparison outputs before collecting new data
# -> benchmarks/compare/out/latest/direct-comparison.md
# -> benchmarks/compare/out/latest/letgo-suite-comparison.md
```

```bash
python3 benchmarks/cross_lang_bench.py        # CPython
bun     benchmarks/cross_lang_bench.js        # Bun; Node fallback is supported by collect.sh
lg      benchmarks/cross_lang_bench.clj       # let-go
```

[let-go](https://github.com/nooga/let-go) is a small Clojure-like language
with a bytecode stack VM written in Go. Install with Homebrew:

```bash
brew tap nooga/let-go https://github.com/nooga/let-go
brew install let-go
```

(Or build from source — `go install github.com/nooga/let-go@latest`.) The
`.clj` file is a let-go port of the same algorithms, analogous to the `.py`
and `.js` files — not portable Clojure source. Optional runtimes may produce a
whole-file `# SKIPPED` marker, but malformed benchmark-looking lines, duplicate
results, missing result payloads, and mixed skip/output files are rejected.

Benchmark chart generators read from `benchmarks/benchmark-history.json` and fail
fast on missing or non-positive required values. `make docs-check` also validates
the README benchmark table and the Python summary parser, including decimal
`ns/op` values from fast Go benchmarks.

## Historical Optimization Session Progress

Session start → final (best-of-5 min values):

| Benchmark | Start | Final | Speedup |
|---|---:|---:|---:|
| nbody | 34.2ms | **0.006ms** | **5700×** |
| mandelbrot | 159ms | **0.116ms** | **1370×** |
| spectral-norm | 70ms | **0.136ms** | **515×** |
| binary-trees | 528ms | **4.24ms** | **125×** |
| fannkuch | 94.1ms | **0.244ms** | **386×** |
| word-frequency | 279.9ms | **0.533ms** | **525×** |
| pidigits | 0.10ms | **0.047ms** | **2.1×** |
| fasta | 0.22ms | **0.139ms** | **1.6×** |

See [OPTIMIZATION_REPORT.md](../docs/OPTIMIZATION_REPORT.md) for the full architecture documentation.

## Mirrored let-go suite (2026-12-01)

Three warmups and ten timed processes per runtime and workload. Values are mean milliseconds per process, including startup.

| Benchmark | let-go | go-joker | Winner |
|---|---:|---:|---|
| fib | 1943.1 | 367.7 | go-joker |
| loop-recur | 71.5 | 29.3 | go-joker |
| map-filter | 10.9 | 24.1 | let-go |
| persistent-map | 33.8 | 42.6 | let-go |
| reduce | 83.9 | 25.4 | go-joker |
| tak | 2145.1 | 3058.8 | let-go |
| transducers | 10.4 | 27.2 | let-go |

Go-joker won 3/7 (fib, loop-recur, reduce). See the [complete comparison](results/2026-12-01/letgo-suite-comparison.md) and [individual samples](results/2026-12-01/letgo-suite-results.json).

## Language Compliance Suite

Clojure language compliance is tracked separately from runtime speed using:

```bash
make parity
# -> docs/DIVERGENCE_MATRIX.md

make jank-subset
# -> runs imported jank-lang/clojure-test-suite smoke subset
```

Current result: **271/271 pass (100%)** plus **7/7 imported jank-suite smoke files**.
