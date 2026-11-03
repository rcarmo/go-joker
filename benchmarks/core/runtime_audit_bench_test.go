package core_test

import (
	core "github.com/rcarmo/go-joker/v42/core"
	types "github.com/rcarmo/go-joker/v42/core/types"
	"testing"
)

// The same source and expected values are used for baseline/candidate profiling.
func BenchmarkRuntimeAudit(b *testing.B) {
	for _, tc := range []struct {
		name, source string
		want         int
	}{
		{"RangeReduce", `(reduce + 0 (range 1000))`, 499500},
		{"PurePipeline", `(reduce + 0 (map (fn [x] (* x x)) (filter even? (range 1000))))`, 166167000},
		{"EffectfulMapper", `(let [n (atom 0)] (reduce + 0 (map (fn [x] (swap! n inc) x) (range 100))))`, 4950},
		{"Transducer", `(transduce (comp (map inc) (filter even?) (take 100)) + 0 (range 1000))`, 10100},
	} {
		b.Run(tc.name, func(b *testing.B) {
			expr := compileBenchExpr(b, tc.source)
			got := core.Eval(expr, nil)
			if v, ok := got.(types.Int); !ok || v.I != tc.want {
				b.Fatalf("unexpected result: %T %v", got, got)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				core.Eval(expr, nil)
			}
		})
	}
}
