# Go benchmark samples (2026-12-01)

7 packages; ten samples per row. Most samples use a nominal 250 ms run. ASCII cold classification used 1,000 iterations per sample; ASCII record batches used 500 iterations in each of ten fresh processes. Variation is sample standard deviation divided by the median. See [environment.txt](environment.txt) and [raw benchmark measurements](go-samples.txt).

## `benchmarks/core`

| Benchmark | Median ns/op | B/op | Allocations/op | Variation |
|---|---:|---:|---:|---:|
| `ArrayVectorAssoc35` | 11806 | 5688 | 26 | 14.2% |
| `ASCIIColdClassification/1024` | 282.4 | 111.5 | 2 | 31.2% |
| `ASCIIColdClassification/16384` | 2062.5 | 112.5 | 2 | 7.7% |
| `ASCIIColdClassification/64` | 246.35 | 127 | 2 | 36.7% |
| `ASCIIRecordBatch` | 137420.5 | 15607.5 | 302 | 4.2% |
| `CallProc0` | 1049.5 | 16 | 1 | 3.9% |
| `CallProc1` | 760.05 | 32 | 2 | 2.8% |
| `CallProc2` | 988.85 | 64 | 2 | 2.2% |
| `CallProc3` | 1318 | 48 | 1 | 14.3% |
| `CLBGBinaryTrees` | 347055745 | 38184976 | 1275902 | 7.4% |
| `CLBGBinaryTreesBestJoker` | 9455699.5 | 2850856 | 178179 | 12.3% |
| `CLBGBinaryTreesParallel` | 178153107 | 38218696 | 1276423 | 3.4% |
| `CLBGFannkuchRedux` | 467015054.5 | 76879312 | 2158601.5 | 9.0% |
| `CLBGFannkuchReduxBestJoker` | 233042 | 216 | 5 | 3.8% |
| `CLBGFasta` | 673189 | 199292.5 | 14844 | 13.3% |
| `CLBGKnucleotide` | 647175.5 | 29110 | 2150 | 1.6% |
| `CLBGKnucleotideBestJoker` | 26298.5 | 19736 | 10 | 14.3% |
| `CLBGMandelbrot` | 11597375.5 | 152918 | 9454 | 3.4% |
| `CLBGMandelbrotBestJoker` | 131030 | 40 | 2 | 3.4% |
| `CLBGNBody` | 98918315.5 | 17931312 | 457839 | 23.5% |
| `CLBGNBodyBestJoker` | 7585.5 | 24 | 2 | 3.9% |
| `CLBGPidigits` | 2787276 | 592273 | 17098 | 8.5% |
| `CLBGRegexRedux` | 249365 | 51166 | 709 | 15.5% |
| `CLBGRegexReduxBestJoker` | 163186.5 | 41275 | 336 | 24.6% |
| `CLBGReverseComplement` | 1690043 | 282605.5 | 8894 | 24.6% |
| `CLBGReverseComplementBestJoker` | 677.3 | 224 | 2 | 15.0% |
| `CLBGSpectralNorm` | 48793391.5 | 5871334 | 154064 | 5.9% |
| `CLBGSpectralNormBestJoker` | 164560.5 | 1272 | 5 | 5.7% |
| `ClosureCapture` | 1354.5 | 160 | 6 | 9.6% |
| `DecodeHTMLMedium` | 1877416 | 305601 | 9430 | 24.3% |
| `DecodeHTMLSmall` | 347881 | 50580 | 1768 | 17.2% |
| `EvalArithmeticLoop` | 756214.5 | 279 | 4 | 4.0% |
| `EvalMapUpdateLoop` | 43889007 | 8450099 | 196364 | 14.4% |
| `EvalMapUpdateLoopBestJoker` | 2616 | 24 | 2 | 5.5% |
| `EvalRecursiveFib` | 140703866 | 7212280 | 450899 | 7.6% |
| `EvalTailRecursiveSum` | 144627.5 | 433 | 10 | 5.2% |
| `EvalTailRecursiveSumLoopRecur` | 145868.5 | 225 | 4 | 4.9% |
| `EvalWordFrequency` | 1266118 | 594952 | 8057 | 10.2% |
| `Fib10` | 3776.5 | 32 | 2 | 5.4% |
| `Fib20` | 347563 | 40.5 | 3 | 5.4% |
| `GoID` | 2104.5 | 0 | 0 | 2.9% |
| `GoSliceF64Sum` | 1512 | 0 | 0 | 4.7% |
| `IntMultiplySmall` | 64.545 | 16 | 2 | 15.9% |
| `InvoiceTotals` | 1574613 | 248780 | 9521 | 18.7% |
| `IRCharCompareLoop` | 82863.5 | 8352 | 261 | 11.8% |
| `IRInlineCollectionHelperLoop` | 5973410.5 | 803923 | 30410 | 15.0% |
| `IRInlineSmallHelperLoop` | 98049.5 | 20302 | 2481 | 20.6% |
| `IRStringAppendCharLoop` | 29433 | 5688 | 170 | 5.0% |
| `IRStringBuilderLoop` | 143044.5 | 49088 | 749 | 11.8% |
| `IRStringPrependBuilderLoop` | 73099.5 | 24888 | 488 | 7.4% |
| `IRTypedGenericStringNthLoop` | 64963 | 16008 | 361 | 12.2% |
| `IRTypedIntVectorLoop` | 1173319.5 | 641076.5 | 3801 | 11.1% |
| `IRTypedStringIntMapLoop` | 7438944.5 | 1124923.5 | 33520 | 10.4% |
| `IRTypedStringLoop` | 61004.5 | 16056 | 363 | 9.5% |
| `LoopRecur1M` | 1297648 | 317.5 | 4 | 9.9% |
| `MapAssoc100` | 216802 | 81355 | 904 | 18.5% |
| `ParseJSONMedium` | 4212031 | 624342.5 | 21371 | 9.6% |
| `ParseJSONSmall` | 937640 | 136434.5 | 4629 | 3.9% |
| `ParseXMLMedium` | 6045584 | 788049 | 28742 | 14.1% |
| `ParseXMLSmall` | 1279339 | 177800 | 6436 | 11.3% |
| `ParseYAMLMedium` | 1928621.5 | 272054.5 | 9580 | 4.4% |
| `ParseYAMLSmall` | 578416 | 82086.5 | 2913 | 11.9% |
| `PublicTypeAnonymousCall` | 708.2 | 128 | 3 | 9.1% |
| `PublicTypeAnonymousCallThreeArgs` | 9605.5 | 1400 | 43 | 6.6% |
| `PublicTypeAnonymousCallTwoArgs` | 1604 | 272 | 7 | 11.1% |
| `PublicTypeLookup` | 5.0385 | 0 | 0 | 2.0% |
| `PublicTypeOrdinaryCalls` | 862.4 | 32 | 2 | 3.6% |
| `PublicTypeParseCatch` | 57360.5 | 13072 | 316 | 9.3% |
| `PVAssoc35` | 13521.5 | 10008 | 35 | 15.6% |
| `ReduceRange10K` | 9231 | 120 | 4 | 6.5% |
| `RegisteredInterpreterCurrent` | 3118.5 | 0 | 0 | 2.6% |
| `RuntimeAudit/EffectfulMapper` | 953641.5 | 181364 | 5312 | 7.3% |
| `RuntimeAudit/PurePipeline` | 16002.5 | 584 | 8 | 3.6% |
| `RuntimeAudit/RangeReduce` | 2255.5 | 120 | 4 | 7.5% |
| `RuntimeAudit/Transducer` | 150125.5 | 7992 | 509 | 9.2% |
| `StringIterCursor` | 220867.5 | 34456 | 1394 | 3.9% |
| `StringIterNth` | 17328.5 | 304 | 10 | 2.6% |
| `StringPoolDistinctPoolsParallel` | 51.765 | 0 | 0 | 9.0% |
| `StringPoolHotReadParallel` | 50.72 | 0 | 0 | 4.4% |
| `StringPoolWriteParallel` | 645.3 | 96.5 | 2 | 9.2% |
| `Tak` | 13001209.5 | 834 | 8 | 4.0% |
| `TransducePipeline` | 74303 | 4392 | 259 | 4.2% |
| `TransientVectorLoop` | 39525 | 6240 | 113 | 10.3% |
| `VectorConj100` | 41462 | 8080 | 115 | 13.1% |
| `WasmArrayF64Sum` | 28842.5 | 0 | 0 | 4.9% |

## `cmd/joker`

| Benchmark | Median ns/op | B/op | Allocations/op | Variation |
|---|---:|---:|---:|---:|
| `StandalonePackaging/compiler` | 114285.5 | 6234 | 68 | 6.9% |
| `StandalonePackaging/legacy` | 101612.5 | 6008 | 62 | 8.0% |

## `examples/graphics/sdl-fluid/internal/fluid`

| Benchmark | Median ns/op | B/op | Allocations/op | Variation |
|---|---:|---:|---:|---:|
| `StepRGBA` | 2790845 | 0 | 0 | 1.9% |

## `std/html`

| Benchmark | Median ns/op | B/op | Allocations/op | Variation |
|---|---:|---:|---:|---:|
| `NativeHTMLMedium` | 727.7 | 464 | 2 | 4.7% |
| `NativeHTMLSmall` | 150.65 | 96 | 2 | 3.7% |

## `std/jit`

| Benchmark | Median ns/op | B/op | Allocations/op | Variation |
|---|---:|---:|---:|---:|
| `DenseBufferKernel` | 51291.5 | 0 | 0 | 2.0% |
| `JITCompiled` | 42.505 | 24 | 2 | 3.8% |
| `JITInterpreted` | 439.95 | 232 | 7 | 3.7% |

## `std/json`

| Benchmark | Median ns/op | B/op | Allocations/op | Variation |
|---|---:|---:|---:|---:|
| `NativeJSONMedium` | 21280 | 17581 | 201 | 3.9% |
| `NativeJSONSmall` | 4931.5 | 3914 | 47 | 4.0% |

## `std/yaml`

| Benchmark | Median ns/op | B/op | Allocations/op | Variation |
|---|---:|---:|---:|---:|
| `NativeYAMLMedium` | 19378.5 | 12304 | 187 | 2.1% |
| `NativeYAMLSmall` | 8740.5 | 7216 | 86 | 3.3% |
