package core

import (
	"sync"

	corert "github.com/rcarmo/go-joker/v42/core/runtime"
	coretypes "github.com/rcarmo/go-joker/v42/core/types"
	corecollections "github.com/rcarmo/go-joker/v42/core/types/collections"
)

// IntRange represents a range of integers [start, end) with step.
// It implements coretypes.Reduce for fast numeric reduction.
type IntRange struct {
	coretypes.InfoHolder
	coretypes.MetaHolder
	start, end, step int
}

func NewIntRange(start, end, step int) *IntRange {
	return &IntRange{start: start, end: end, step: step}
}

func (r *IntRange) ToString(escape bool) string {
	return corecollections.SeqToString(r.Seq(), func(obj coretypes.Object) string { return obj.ToString(escape) })
}
func (r *IntRange) Equals(other interface{}) bool { return coretypes.IsSeqEqual(r.Seq(), other) }
func (r *IntRange) WithInfo(i *coretypes.ObjectInfo) coretypes.Object {
	res := *r
	res.Info = i
	return &res
}
func (r *IntRange) GetType() *coretypes.Type { return TYPE.LazySeq }
func (r *IntRange) Hash() uint32             { return corecollections.HashOrdered(r.Seq()) }
func (r *IntRange) WithMeta(m coretypes.Map) coretypes.Object {
	res := *r
	res.Meta = coretypes.SafeMerge(res.Meta, m)
	return &res
}
func (r *IntRange) SequentialMarker() {}

func (r *IntRange) Seq() coretypes.Seq {
	if r.step > 0 && r.start >= r.end {
		return corecollections.EmptyList
	}
	if r.step < 0 && r.start <= r.end {
		return corecollections.EmptyList
	}
	return r.chunkedSeqFrom(r.start)
}

func (r *IntRange) chunkedSeqFrom(cur int) coretypes.Seq {
	if !r.contains(cur) {
		return corecollections.EmptyList
	}
	buf := make([]coretypes.Object, 0, 32)
	v := cur
	for len(buf) < 32 && r.contains(v) {
		buf = append(buf, coretypes.Int{I: v})
		v = r.nextOrEnd(v)
	}
	chunk := &corecollections.ArrayChunk{Arr: buf, Off: 0, End: len(buf)}
	var rest coretypes.Seq
	if r.contains(v) {
		rest = &corecollections.LazySeq{Fn: Proc{Name: "procIntRangeChunkRest", Fn: func(args []coretypes.Object) coretypes.Object {
			return r.chunkedSeqFrom(v)
		}}}
	}
	return &corecollections.ChunkedCons{Chunk: chunk, RestSeq: rest, Idx: 0}
}

func (r *IntRange) Count() int {
	if r.step == 0 {
		panic(coretypes.RuntimeError("range: step must not be 0"))
	}
	if r.isEmpty() {
		return 0
	}
	var distance, stride uint
	if r.step > 0 {
		distance = uint(r.end) - uint(r.start)
		stride = uint(r.step)
	} else {
		distance = uint(r.start) - uint(r.end)
		stride = 0 - uint(r.step)
	}
	n := distance / stride
	if distance%stride != 0 {
		n++
	}
	if n > uint(coretypes.MaxInt) {
		panic(coretypes.RuntimeError("range count exceeds maximum Int"))
	}
	return int(n)
}
func (r *IntRange) nextOrEnd(current int) int {
	next, ok := rangeNext(current, r.step)
	if !ok {
		return r.end
	}
	return next
}

func (r *IntRange) Reduce(f coretypes.Callable) coretypes.Object {
	if r.isEmpty() {
		return f.Call(nil)
	}
	if result, ok := r.reduceFast(f); ok {
		return result
	}
	acc := coretypes.Object(coretypes.Int{I: r.start})
	for i := r.nextOrEnd(r.start); r.contains(i); i = r.nextOrEnd(i) {
		acc = call2(f, acc, coretypes.Int{I: i})
		if corert.IsReduced(acc) {
			return corert.DerefReduced(acc)
		}
	}
	return acc
}

func (r *IntRange) ReduceInit(f coretypes.Callable, init coretypes.Object) coretypes.Object {
	if result, ok := r.reduceInitFast(f, init); ok {
		return result
	}
	acc := init
	for i := r.start; r.contains(i); i = r.nextOrEnd(i) {
		acc = call2(f, acc, coretypes.Int{I: i})
		if corert.IsReduced(acc) {
			return corert.DerefReduced(acc)
		}
	}
	return acc
}

func (r *IntRange) isEmpty() bool {
	return (r.step > 0 && r.start >= r.end) || (r.step < 0 && r.start <= r.end)
}

func (r *IntRange) contains(i int) bool {
	return (r.step > 0 && i < r.end) || (r.step < 0 && i > r.end)
}

type hotReducerKind byte

const (
	hotReducerNone hotReducerKind = iota
	hotReducerAdd
	hotReducerMultiply
	hotReducerMax
	hotReducerMin
	hotReducerUncheckedAdd
	hotReducerUncheckedMultiply
)

func checkedReducerInt(kind hotReducerKind, a, b int) (int, bool) {
	switch kind {
	case hotReducerAdd:
		v := a + b
		return v, !((b > 0 && v < a) || (b < 0 && v > a))
	case hotReducerMultiply:
		v := a * b
		return v, a == 0 || ((a != -1 || b != coretypes.MinInt) && (b != -1 || a != coretypes.MinInt) && v/a == b)
	case hotReducerUncheckedAdd:
		return a + b, true
	case hotReducerUncheckedMultiply:
		return a * b, true
	case hotReducerMax:
		if a > b {
			return a, true
		}
		return b, true
	case hotReducerMin:
		if a < b {
			return a, true
		}
		return b, true
	}
	return 0, false
}
func checkedSquare(v coretypes.Int) coretypes.Object {
	if n, ok := checkedReducerInt(hotReducerMultiply, v.I, v.I); ok {
		return coretypes.Int{I: n}
	}
	return coretypes.IntOps{}.Multiply(v, v)
}

func (r *IntRange) reduceFast(f coretypes.Callable) (coretypes.Object, bool) {
	if hotReducerFor(f) == hotReducerNone {
		return nil, false
	}
	tail := *r
	tail.start = r.nextOrEnd(r.start)
	return tail.reduceInitFast(f, coretypes.Int{I: r.start})
}
func (r *IntRange) reduceInitFast(f coretypes.Callable, init coretypes.Object) (coretypes.Object, bool) {
	if result, ok := r.reduceMapAssocFast(f, init); ok {
		return result, true
	}
	kind := hotReducerFor(f)
	if kind == hotReducerNone {
		return nil, false
	}
	name := hotReducerKindName(kind)
	if initial, ok := init.(coretypes.Int); ok {
		acc := initial.I
		if r.step == 1 && kind == hotReducerAdd {
			for i := r.start; i < r.end; i++ {
				next := acc + i
				if (i > 0 && next < acc) || (i < 0 && next > acc) {
					promoted := coretypes.Object(coretypes.IntOps{}.Add(coretypes.Int{I: acc}, coretypes.Int{I: i}))
					for j := i + 1; j < r.end; j++ {
						promoted = call2(f, promoted, coretypes.Int{I: j})
						if corert.IsReduced(promoted) {
							return corert.DerefReduced(promoted), true
						}
					}
					return promoted, true
				}
				acc = next
			}
			return coretypes.Int{I: acc}, true
		}
		for i := r.start; r.contains(i); i = r.nextOrEnd(i) {
			if next, ok := checkedReducerInt(kind, acc, i); ok {
				acc = next
				continue
			}
			// Only this arithmetic operation overflows. Earlier inputs are not replayed.
			promoted := reduceStepFastByName(f, name, coretypes.Int{I: acc}, coretypes.Int{I: i})
			for j := r.nextOrEnd(i); r.contains(j); j = r.nextOrEnd(j) {
				promoted = call2(f, promoted, coretypes.Int{I: j})
			}
			return promoted, true
		}
		return coretypes.Int{I: acc}, true
	}
	acc := init
	for i := r.start; r.contains(i); i = r.nextOrEnd(i) {
		acc = reduceStepFastByName(f, name, acc, coretypes.Int{I: i})
	}
	return acc, true
}

func (r *IntRange) reduceMapAssocFast(f coretypes.Callable, init coretypes.Object) (coretypes.Object, bool) {
	fn, ok := f.(*Fn)
	if !ok || fn == nil || fn.fnExpr == nil || len(fn.fnExpr.arities) != 1 || fn.fnExpr.variadic != nil {
		return nil, false
	}
	m, ok := init.(coretypes.Map)
	if !ok {
		return nil, false
	}
	arity := fn.fnExpr.arities[0]
	if len(arity.args) != 2 || len(arity.body) != 1 {
		return nil, false
	}
	pf := guessFnParamFrame(arity.body, 2)
	if pf < 0 {
		pf = 1
	}
	call, ok := arity.body[0].(*CallExpr)
	if !ok || len(call.args) != 3 {
		return nil, false
	}
	vref, ok := call.callable.(*VarRefExpr)
	if !ok || coreVarToProcName(vref.vr) != "procAssoc" {
		return nil, false
	}
	base, ok := call.args[0].(*BindingExpr)
	if !ok || base.binding.frame != pf || base.binding.index != 0 {
		return nil, false
	}
	if assocUsesAccumulator(call.args[1], pf) || assocUsesAccumulator(call.args[2], pf) {
		return nil, false
	}
	keyFn := compileIntExpr2(call.args[1], nil, pf, &nativeRecursiveEntry{arity: 2})
	valFn := compileIntExpr2(call.args[2], nil, pf, &nativeRecursiveEntry{arity: 2})
	if keyFn == nil || valFn == nil {
		return nil, false
	}
	// Only fuse expressions whose primitive bindings retain their original values.
	if !nativeCoreBindingsUnchanged() {
		return nil, false
	}
	tm := coretypes.MapToTransient(m)
	for i := r.start; r.contains(i); i = r.nextOrEnd(i) {
		var key, value int
		overflow := false
		func() {
			defer func() {
				if failure := recover(); failure != nil {
					if failure != nativeIntegerOverflow {
						panic(failure)
					}
					overflow = true
				}
			}()
			key = keyFn(0, i)
			value = valFn(0, i)
		}()
		if overflow {
			acc := coretypes.Object(tm.ToPersistent())
			for j := i; r.contains(j); j = r.nextOrEnd(j) {
				acc = call2(f, acc, coretypes.Int{I: j})
				if corert.IsReduced(acc) {
					return corert.DerefReduced(acc), true
				}
			}
			return acc, true
		}
		tm.AssocInPlace(coretypes.Int{I: key}, coretypes.Int{I: value})
	}
	return tm.ToPersistent(), true
}

// The compiled map builder passes only the index as an integer. Accumulator
// references must retain their actual Map value through ordinary evaluation.
func assocUsesAccumulator(expr Expr, frame int) bool {
	switch e := expr.(type) {
	case *BindingExpr:
		return e.binding.frame == frame && e.binding.index == 0
	case *CallExpr:
		for _, arg := range e.args {
			if assocUsesAccumulator(arg, frame) {
				return true
			}
		}
	case *IfExpr:
		return assocUsesAccumulator(e.cond, frame) || assocUsesAccumulator(e.positive, frame) || assocUsesAccumulator(e.negative, frame)
	}
	return false
}

// Original core values are immutable identity anchors, not caches of user functions.
type builtinProcIdentity struct {
	name    string
	pkg     string
	funcval uintptr
	fn      func([]coretypes.Object) coretypes.Object
	owner   *Var
}

type builtinProcSet struct {
	identities []*builtinProcIdentity
}

func (i builtinProcIdentity) matches(p Proc) bool {
	return i.name == p.Name && i.pkg == p.Package && i.funcval == procFnIdentityPtr(p.Fn)
}

type builtinValueIdentity struct {
	kind    byte
	fn      *Fn
	proc    *Proc
	funcval uintptr
	other   coretypes.Object
}

var builtinCoreValues map[*Var]coretypes.Object
var builtinCoreIdentities map[*Var]builtinValueIdentity
var builtinCoreVars map[string]*Var
var builtinProcValues map[string][]builtinProcIdentity
var builtinCompatProcValues sync.Map // string Proc name -> *builtinProcSet
var builtinCompatProcByVar sync.Map  // *Var -> *builtinProcIdentity
var builtinCompatValues sync.Map     // *Var -> runtime-installed compatibility wrapper
var builtinReduceFn *Fn
var builtinReducerNames map[*Fn]string
var builtinReducerDeps map[*Fn][]*Var
var builtinEvenDeps, builtinSquareDeps []*Var

func init() {
	builtinCoreValues = make(map[*Var]coretypes.Object)
	builtinCoreIdentities = make(map[*Var]builtinValueIdentity)
	builtinCoreVars = make(map[string]*Var)
	builtinProcValues = make(map[string][]builtinProcIdentity)
	for _, v := range GLOBAL_ENV.CoreNamespace.mappings {
		builtinCoreValues[v] = v.Value
		builtinCoreVars[v.name.ToString(false)] = v
		identity := builtinValueIdentity{other: v.Value}
		switch value := v.Value.(type) {
		case *Fn:
			identity.kind = 1
			identity.fn = value
		case *Proc:
			identity.kind = 2
			identity.proc = value
		case Proc:
			identity.kind = 3
			identity.funcval = procFnIdentityPtr(value.Fn)
			builtinProcValues[value.Name] = append(builtinProcValues[value.Name], builtinProcIdentity{name: value.Name, pkg: value.Package, funcval: identity.funcval, fn: value.Fn})
		}
		builtinCoreIdentities[v] = identity
	}
	builtinReducerNames = make(map[*Fn]string)
	builtinReducerDeps = make(map[*Fn][]*Var)
	for _, entry := range []struct{ name, primitive string }{{"+", "add__"}, {"*", "multiply__"}, {"max", "max__"}, {"min", "min__"}, {"unchecked-add", "unchecked-add__"}, {"unchecked-add-int", "unchecked-add-int__"}, {"unchecked-multiply", "unchecked-multiply__"}, {"unchecked-multiply-int", "unchecked-multiply-int__"}} {
		if v := GLOBAL_ENV.CoreNamespace.Resolve(entry.name); v != nil {
			if fn, ok := v.Value.(*Fn); ok {
				builtinReducerNames[fn] = hotReducerSymbol(entry.name)
				builtinReducerDeps[fn] = coreDependencyVars(entry.primitive)
			}
		}
	}
	builtinEvenDeps = coreDependencyVars("integer?", "instance?", "bit-and", "bit-and__", "int__")
	builtinSquareDeps = coreDependencyVars("*", "multiply__")
	if v := GLOBAL_ENV.CoreNamespace.Resolve("reduce"); v != nil {
		builtinReduceFn, _ = v.Value.(*Fn)
	}
}

func updateBuiltinCompatProc(name string, owner *Var, add *builtinProcIdentity) {
	for {
		current, loaded := builtinCompatProcValues.Load(name)
		identities := []*builtinProcIdentity(nil)
		if loaded {
			identities = current.(*builtinProcSet).identities
		}
		next := make([]*builtinProcIdentity, 0, len(identities)+1)
		for _, existing := range identities {
			if existing.owner != owner && existing != add {
				next = append(next, existing)
			}
		}
		if add != nil {
			next = append(next, add)
		}
		updated := &builtinProcSet{identities: next}
		if !loaded {
			if _, raced := builtinCompatProcValues.LoadOrStore(name, updated); !raced {
				return
			}
			continue
		}
		if builtinCompatProcValues.CompareAndSwap(name, current, updated) {
			return
		}
	}
}

func registerBuiltinCompat(v *Var) {
	if v == nil {
		return
	}
	value := v.Value
	builtinCompatValues.Store(v, value)
	if previous, ok := builtinCompatProcByVar.Load(v); ok {
		old := previous.(*builtinProcIdentity)
		updateBuiltinCompatProc(old.name, v, nil)
		builtinCompatProcByVar.Delete(v)
	}
	p, ok := value.(Proc)
	if !ok {
		return
	}
	identity := &builtinProcIdentity{name: p.Name, pkg: p.Package, funcval: procFnIdentityPtr(p.Fn), fn: p.Fn, owner: v}
	builtinCompatProcByVar.Store(v, identity)
	updateBuiltinCompatProc(identity.name, v, identity)
}

func canonicalCoreVar(vr *Var, names ...string) bool {
	if vr == nil {
		return false
	}
	name := ""
	if len(names) > 0 {
		name = names[0]
	} else {
		name = vr.name.ToString(false)
	}
	expected := builtinCoreVars[name]
	if expected == nil {
		return canonicalCoreCallable(name, vr.Value)
	}
	return vr == expected && (builtinValueUnchanged(vr) || builtinCompatUnchanged(vr))
}
func canonicalCoreCallable(name string, value interface{}) bool {
	v := builtinCoreVars[name]
	if v == nil {
		v = GLOBAL_ENV.CoreNamespace.Resolve(name)
		if v == nil {
			return false
		}
	}
	if numericPrimitiveEqual(builtinCoreValues[v], value) {
		return true
	}
	if compat, ok := builtinCompatValues.Load(v); ok {
		return numericPrimitiveEqual(compat.(coretypes.Object), value)
	}
	return false
}
func builtinCompatUnchanged(v *Var) bool {
	compat, ok := builtinCompatValues.Load(v)
	return ok && numericPrimitiveEqual(compat.(coretypes.Object), v.Value)
}
func builtinValueUnchanged(v *Var) bool {
	expected, ok := builtinCoreIdentities[v]
	if !ok {
		return numericPrimitiveEqual(builtinCoreValues[v], v.Value)
	}
	switch expected.kind {
	case 1:
		actual, ok := v.Value.(*Fn)
		return ok && actual == expected.fn
	case 2:
		actual, ok := v.Value.(*Proc)
		return ok && actual == expected.proc
	case 3:
		actual, ok := v.Value.(Proc)
		if !ok {
			return false
		}
		original, ok := expected.other.(Proc)
		return ok && actual.Name == original.Name && actual.Package == original.Package && procFnIdentityPtr(actual.Fn) == expected.funcval
	default:
		return numericPrimitiveEqual(expected.other, v.Value)
	}
}
func canonicalCoreProc(p Proc) bool {
	for _, original := range builtinProcValues[p.Name] {
		if original.matches(p) {
			return true
		}
	}
	if current, ok := builtinCompatProcValues.Load(p.Name); ok {
		for _, original := range current.(*builtinProcSet).identities {
			if original.matches(p) {
				return true
			}
		}
	}
	return false
}
func coreDependencyVars(names ...string) []*Var {
	deps := make([]*Var, 0, len(names))
	for _, name := range names {
		v := GLOBAL_ENV.CoreNamespace.Resolve(name)
		if v == nil {
			return []*Var{nil}
		}
		deps = append(deps, v)
	}
	return deps
}
func coreDependenciesUnchanged(deps []*Var) bool {
	for _, v := range deps {
		if v == nil || !builtinValueUnchanged(v) {
			return false
		}
	}
	return true
}
func hotReducerFor(f coretypes.Callable) hotReducerKind {
	switch c := f.(type) {
	case *Fn:
		if name := builtinReducerNames[c]; name != "" && coreDependenciesUnchanged(builtinReducerDeps[c]) {
			return hotReducerNameKind(name)
		}
	case Proc:
		if canonicalCoreProc(c) {
			return hotReducerNameKind(c.Name)
		}
	}
	return hotReducerNone
}

func hotReducerName(f coretypes.Callable) string {
	return hotReducerKindName(hotReducerFor(f))
}

func hotReducerNameKind(name string) hotReducerKind {
	switch name {
	case "procAdd":
		return hotReducerAdd
	case "procMultiply":
		return hotReducerMultiply
	case "procMax":
		return hotReducerMax
	case "procMin":
		return hotReducerMin
	case "procunchecked-add", "procunchecked-add-int":
		return hotReducerUncheckedAdd
	case "procunchecked-multiply", "procunchecked-multiply-int":
		return hotReducerUncheckedMultiply
	default:
		return hotReducerNone
	}
}

func hotReducerKindName(kind hotReducerKind) string {
	switch kind {
	case hotReducerAdd:
		return "procAdd"
	case hotReducerMultiply:
		return "procMultiply"
	case hotReducerMax:
		return "procMax"
	case hotReducerMin:
		return "procMin"
	case hotReducerUncheckedAdd:
		return "procunchecked-add"
	case hotReducerUncheckedMultiply:
		return "procunchecked-multiply"
	default:
		return ""
	}
}
func hotReducerSymbol(sym string) string {
	switch sym {
	case "+":
		return "procAdd"
	case "*":
		return "procMultiply"
	case "max":
		return "procMax"
	case "min":
		return "procMin"
	case "unchecked-add", "unchecked-add-int":
		return "procunchecked-add"
	case "unchecked-multiply", "unchecked-multiply-int":
		return "procunchecked-multiply"
	}
	return ""
}

// rangeNext never wraps a finite machine-integer range back into its domain.
func rangeNext(current, step int) (int, bool) {
	if step > 0 && current > coretypes.MaxInt-step {
		return 0, false
	}
	if step < 0 && current < coretypes.MinInt-step {
		return 0, false
	}
	return current + step, true
}

// intRangeSeq is the lazy seq view of an IntRange
type intRangeSeq struct {
	coretypes.InfoHolder
	coretypes.MetaHolder
	r   *IntRange
	cur int
}

func (s *intRangeSeq) ToString(escape bool) string {
	return corecollections.SeqToString(s, func(obj coretypes.Object) string { return obj.ToString(escape) })
}
func (s *intRangeSeq) Equals(other interface{}) bool { return coretypes.IsSeqEqual(s, other) }
func (s *intRangeSeq) WithInfo(info *coretypes.ObjectInfo) coretypes.Object {
	res := *s
	res.Info = info
	return &res
}
func (s *intRangeSeq) GetType() *coretypes.Type { return TYPE.LazySeq }
func (s *intRangeSeq) Hash() uint32             { return corecollections.HashOrdered(s) }
func (s *intRangeSeq) WithMeta(m coretypes.Map) coretypes.Object {
	res := *s
	res.Meta = coretypes.SafeMerge(res.Meta, m)
	return &res
}
func (s *intRangeSeq) Seq() coretypes.Seq      { return s }
func (s *intRangeSeq) SequentialMarker()       {}
func (s *intRangeSeq) First() coretypes.Object { return coretypes.Int{I: s.cur} }
func (s *intRangeSeq) Rest() coretypes.Seq {
	next := s.r.nextOrEnd(s.cur)
	if s.r.step > 0 && next >= s.r.end {
		return corecollections.EmptyList
	}
	if s.r.step < 0 && next <= s.r.end {
		return corecollections.EmptyList
	}
	return &intRangeSeq{r: s.r, cur: next}
}
func (s *intRangeSeq) IsEmpty() bool {
	if s.r.step == 0 {
		return false // infinite range
	}
	if s.r.step > 0 {
		return s.cur >= s.r.end
	}
	return s.cur <= s.r.end
}
func (s *intRangeSeq) Cons(obj coretypes.Object) coretypes.Seq {
	return &corecollections.ConsSeq{FirstValue: obj, RestValue: s}
}

// maybeOverrideRange installs the IntRange-backed range wrapper after core.joke is loaded.
// It may be called multiple times; it only wraps the original range once.
func maybeOverrideRange() {
	ns := GLOBAL_ENV.CoreNamespace
	if ns == nil {
		return
	}
	rangeVr := ns.Resolve("range")
	if rangeVr == nil {
		return
	}
	if !canonicalCoreVar(rangeVr, "range") {
		return
	}
	if p, ok := rangeVr.Value.(Proc); ok && p.Name == "procRangeFast" {
		return
	}
	origRange, ok := rangeVr.Value.(coretypes.Callable)
	if !ok {
		return
	}

	rangeVr.Value = makeRangeFastProc(origRange)
	registerBuiltinCompat(rangeVr)
}

func makeRangeFastProc(origRange coretypes.Callable) Proc {
	return Proc{Name: "procRangeFast", Fn: func(args []coretypes.Object) coretypes.Object {
		switch len(args) {
		case 1:
			if end, ok := args[0].(coretypes.Int); ok {
				return NewIntRange(0, end.I, 1)
			}
		case 2:
			if start, ok := args[0].(coretypes.Int); ok {
				if end, ok := args[1].(coretypes.Int); ok {
					return NewIntRange(start.I, end.I, 1)
				}
			}
		case 3:
			if start, ok := args[0].(coretypes.Int); ok {
				if end, ok := args[1].(coretypes.Int); ok {
					if step, ok := args[2].(coretypes.Int); ok && step.I != 0 {
						return NewIntRange(start.I, end.I, step.I)
					}
				}
			}
		}
		return origRange.Call(args)
	}}
}
