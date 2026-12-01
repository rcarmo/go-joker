# let-go benchmark suite comparison

Benchmarks mirrored from `nooga/let-go/benchmark` (`fib`, `loop-recur`, `map-filter`, `persistent-map`, `reduce`, `tak`, `transducers`).

Warmups: 3; timed runs: 10. Values are mean milliseconds per process, including startup (lower is better).

| Benchmark | let-go | go-joker | Winner |
|---|---:|---:|---|
| fib | 1943.1 | 367.7 | go-joker |
| loop-recur | 71.5 | 29.3 | go-joker |
| map-filter | 10.9 | 24.1 | let-go |
| persistent-map | 33.8 | 42.6 | let-go |
| reduce | 83.9 | 25.4 | go-joker |
| tak | 2145.1 | 3058.8 | let-go |
| transducers | 10.4 | 27.2 | let-go |

## Runtime notes

- let-go: all benchmarks ran.
- go-joker: all benchmarks ran.
