# Direct runtime comparison

Generated from `benchmark-history.json` (Joker) and cross-language runtime scripts. Values are ms/op; lower is better.

| Benchmark | Joker | Python | Bun/Node | Goja | let-go | Winner |
|---|---:|---:|---:|---:|---:|---|
| arithmetic-loop | 0.5294075 | 3.678627 | 0.287558 | 11.703419 | 9.466406 | Bun/Node |
| recursive-fib | 46.239642 | 10.14793 | 1.185478 | 45.186586 | 28.708244 | Bun/Node |
| tail-recursive-sum | 0.097524 | 2.806223 | 0.259548 | 7.500737 | 5.48603 | Joker |
| map-update-loop | 0.001737 | 0.223847 | 0.247949 | 1.114977 | 3.498461 | Joker |
| word-frequency | 0.8204285 | 0.410279 | 0.207822 | 0.998994 | 23.736372 | Bun/Node |
| nbody | 0.005211 | 0.354385 | 0.246452 | 2.967702 | 1.914784 | Joker |
| spectral-norm | 0.1101805 | 9.107347 | 0.997835 | 40.321913 | 31.285088 | Joker |
| binary-trees | 5.215306 | 19.981055 | 4.121116 | 158.015088 | 100.998096 | Bun/Node |
| fannkuch | 0.159439 | 5.066786 | 0.628781 | 17.687315 | 15.53329 | Joker |
| mandelbrot | 0.089865 | 2.321348 | 0.619454 | 19.664765 | 9.1201 | Joker |
| fasta | 0.4164575 | 0.060524 | 0.068548 | 0.252092 | 0.133422 | Python |
| knucleotide | 0.0234 | 0.039724 | 0.172084 | 0.252216 | 0.53442 | Joker |
| reverse-complement | 0.0005019 | 0.011486 | 0.037861 | 0.061248 | 0.161988 | Joker |
| regex-redux | 0.1064345 | 0.111915 | 0.041443 | 0.081594 | 0.070673 | Bun/Node |
| pidigits | 1.4690565 | 0.060735 | 0.123993 | 0.225342 | 0.303135 | Python |
