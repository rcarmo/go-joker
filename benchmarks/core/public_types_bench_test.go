package core_test

import (
	"strings"
	"testing"

	core "github.com/rcarmo/go-joker/v42/core"
	types "github.com/rcarmo/go-joker/v42/core/types"
)

func BenchmarkPublicTypeLookup(b *testing.B) {
	names := []string{"Error", "Int", "Double", "Seq", "Vector", "coretypes.Error", "corecollections.Vector"}
	keys := make([]*string, len(names))
	for i, n := range names {
		keys[i] = core.STRINGS.Intern(n)
		if core.TYPES.Lookup(keys[i]) == nil {
			b.Fatal(n)
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if core.TYPES.Lookup(keys[i%len(keys)]) == nil {
			b.Fatal("missing type")
		}
	}
}
func BenchmarkPublicTypeParseCatch(b *testing.B) {
	source := `(fn [^Int n] (try (throw (ex-info "test" {})) (catch Error e n)))`
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		obj, e := core.TryRead(core.NewReader(strings.NewReader(source), "<public-type-bench>"))
		if e != nil {
			b.Fatal(e)
		}
		if _, e = core.TryParse(obj, &core.ParseContext{GlobalEnv: core.GLOBAL_ENV}); e != nil {
			b.Fatal(e)
		}
	}
}
func BenchmarkPublicTypeOrdinaryCalls(b *testing.B) {
	// Representative tree-walker calls must not scan every namespace Var merely
	// to discover whether an anonymous function is the built-in reduce.
	evalBenchForms(b, `(def public-type-call (fn [x] (inc x)))`)
	expr := compileBenchExpr(b, `(public-type-call 41)`)
	if got := core.Eval(expr, nil).(types.Int).I; got != 42 {
		b.Fatal(got)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		core.Eval(expr, nil)
	}
}

func BenchmarkPublicTypeAnonymousCall(b *testing.B) {
	expr := compileBenchExpr(b, `((fn [x] x) 42)`)
	if got := core.Eval(expr, nil).(types.Int).I; got != 42 {
		b.Fatal(got)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		core.Eval(expr, nil)
	}
}

func BenchmarkPublicTypeAnonymousCallTwoArgs(b *testing.B) {
	expr := compileBenchExpr(b, `((fn [x y] (+ x y)) 20 22)`)
	if got := core.Eval(expr, nil).(types.Int).I; got != 42 {
		b.Fatal(got)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		core.Eval(expr, nil)
	}
}
func BenchmarkPublicTypeAnonymousCallThreeArgs(b *testing.B) {
	expr := compileBenchExpr(b, `((fn [x y z] (+ x y z)) 10 12 20)`)
	if got := core.Eval(expr, nil).(types.Int).I; got != 42 {
		b.Fatal(got)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		core.Eval(expr, nil)
	}
}
