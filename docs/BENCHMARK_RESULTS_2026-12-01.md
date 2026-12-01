# Benchmark refresh: 2026-12-01

The snapshot measures `77a05a03` on 13th Gen Intel(R) Core(TM) i5-1340P, Linux/amd64, with Go 1.27.3 and `GOMAXPROCS=2`. The latest comparison uses a different CPU from the [September snapshot](BENCHMARK_RESULTS_2026-09-06.md). The time-ratio chart compares v42.12.6 with identical workloads and flags on CPUs 0 and 1. The two refs and four comparison ports ran in five interleaved rounds.

## Direct comparison

The Go run covered **97 scenarios in 7 packages**, including the CLBG suite, interpreter, parser, collection, string, JIT, standalone packaging and fluid-solver benchmarks. Each row has ten samples and reports median time, bytes and allocations per operation. The full suite used no CPU affinity. Most scenarios used 250 ms samples; the four cold ASCII scenarios require the fixed counts recorded with their commands. The repository's Go correctness tests passed before timing.

Python 3.14.4, Bun 1.4.5/JSC, pinned Goja and pinned let-go ran the 15 cross-runtime workloads in five serial processes per port. Each process averaged five iterations; the table uses the median of the five means. All 300 per-process workload results passed validation (15 workloads × 4 ports × 5 processes). Workload wins: Joker **8/15**, Python **2/15**, Bun/JSC **5/15**.

| Selected workload | Portable ms/op | Best-Joker helper ms/op |
|---|---:|---:|
| Binary Trees | 130.8 | 5.215 |
| Mandelbrot | 4.904 | 0.08987 |
| N-body | 45.31 | 0.005211 |
| Fannkuch | 216.5 | 0.1594 |

The portable and helper columns run different implementations of the same workload. The best-Joker figures do not isolate WASM execution. Pidigits uses arbitrary-precision integer quotient and returns 129. That correct fixture is present on both refs in the matched capture; the older pre-correction fixture remains unsuitable for comparison.

## Mirrored let-go suite

Both runtimes passed output checks for all seven shared scripts. The suite measures whole processes (including startup): three warmups and ten timed runs per case and runtime. Go-joker won 3/7 (fib, loop-recur, reduce).

| Benchmark | let-go | go-joker | Winner |
|---|---:|---:|---|
| fib | 1943.1 | 367.7 | go-joker |
| loop-recur | 71.5 | 29.3 | go-joker |
| map-filter | 10.9 | 24.1 | let-go |
| persistent-map | 33.8 | 42.6 | let-go |
| reduce | 83.9 | 25.4 | go-joker |
| tak | 2145.1 | 3058.8 | let-go |
| transducers | 10.4 | 27.2 | let-go |

## Matched release check

The 12-workload regression gate passed against v42.12.6. Two five-sample blocks per revision ran in baseline, candidate, candidate, baseline order on CPUs 0 and 1. Across those 12 workloads, the geometric means were **46.38% lower for time/op**, **54.86% lower for B/op**, and **57.16% lower for allocations/op**.

The initial unpinned batches flagged six timing regressions and one increase in bytes/op. The controlled repeat reproduced none. The 97-scenario table retains the original full-suite observations; use the pinned repeat for release comparisons.

## Data and reproduction

- [Environment and commands](../benchmarks/results/2026-12-01/environment.txt)
- [Go benchmark summary](../benchmarks/results/2026-12-01/go-summary.md), [full-suite samples](../benchmarks/results/2026-12-01/go-samples.txt) and [initial unpinned baseline](../benchmarks/results/2026-12-01/baseline-samples.txt)
- [Regression gate report](../benchmarks/results/2026-12-01/regression-report.txt) and paired samples: [baseline](../benchmarks/results/2026-12-01/paired-baseline.txt), [candidate](../benchmarks/results/2026-12-01/paired-candidate.txt)
- Pinned direct-comparison Go samples: [baseline](../benchmarks/results/2026-12-01/direct-baseline.txt) and [candidate](../benchmarks/results/2026-12-01/direct-candidate.txt)
- [Direct comparison table](../benchmarks/results/2026-12-01/direct-comparison.md) and [port samples](../benchmarks/results/2026-12-01/cross-runtime-samples.json)
- [Mirrored suite samples and validation](../benchmarks/results/2026-12-01/letgo-suite-results.json)
- [Vector script output](../benchmarks/results/2026-12-01/vector.txt)
- [Previous chart inputs and images](../benchmarks/history/2026-09-06/)

The host is a shared workspace; use the recorded variation before interpreting small timing differences. Earlier cross-host figures, parser comparisons without runnable ports and the fixed tool-script quality report remain historical data.
