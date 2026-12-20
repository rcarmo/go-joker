package core

import (
	"unsafe"

	"github.com/rcarmo/go-joker/v42/core/hashutil"
	corert "github.com/rcarmo/go-joker/v42/core/runtime"
	coretypes "github.com/rcarmo/go-joker/v42/core/types"
	corecollections "github.com/rcarmo/go-joker/v42/core/types/collections"
)

// ---- transducer_compat.go ----

// transducer_compat.go — Transducer runtime support with proper Reduced type.
//
// Provides full Clojure transducer semantics:
// - transducer arities for map/filter/take
// - transduce (3-arity and 4-arity)
// - reduced, reduced?, ensure-reduced, unreduced
// - completing (1 and 2-arity)
// - eduction (materialized vector-backed)
// - sequence 2-arity via eduction

// xformKind describes one compiled transducer step.
type xformKind byte

const (
	xformMap xformKind = iota
	xformFilter
	xformTake
)

type xformStep struct {
	kind      xformKind
	intrinsic reducibleIntrinsic
	fn        coretypes.Callable
	n         int
}

// XForm is an internal transducer pipeline representation.
// It is also coretypes.Callable, so it remains compatible with generic transducer use.
type XForm struct {
	coretypes.InfoHolder
	coretypes.MetaHolder
	steps []xformStep
}

func (xf *XForm) ToString(escape bool) string   { return "#object[XForm]" }
func (xf *XForm) Equals(other interface{}) bool { return xf == other }
func (xf *XForm) GetType() *coretypes.Type      { return TYPE.Fn }
func (xf *XForm) Hash() uint32                  { return hashutil.Ptr(uintptr(unsafe.Pointer(xf))) }
func (xf *XForm) WithInfo(info *coretypes.ObjectInfo) coretypes.Object {
	res := *xf
	res.Info = info
	return &res
}
func (xf *XForm) WithMeta(m coretypes.Map) coretypes.Object {
	res := *xf
	res.Meta = coretypes.SafeMerge(res.Meta, m)
	return &res
}

func (xf *XForm) Call(args []coretypes.Object) coretypes.Object {
	runtimeCheckArity(args, 1, 1)
	rf := coretypes.EnsureArgIsCallable(args, 0)
	return buildXFormRF(xf.steps, rf).(coretypes.Object)
}

func buildXFormRF(steps []xformStep, rf coretypes.Callable) coretypes.Callable {
	wrapped := rf
	for i := len(steps) - 1; i >= 0; i-- {
		step := steps[i]
		switch step.kind {
		case xformMap:
			f := step.fn
			downstream := wrapped
			wrapped = Proc{Name: "procMapXfRF", Fn: func(callArgs []coretypes.Object) coretypes.Object {
				switch len(callArgs) {
				case 0:
					return call0(downstream)
				case 1:
					return downstream.Call(callArgs)
				case 2:
					return call2(downstream, callArgs[0], call1(f, callArgs[1]))
				default:
					coretypes.RuntimePanicArityMinMax(len(callArgs), 0, 2)
					return NIL
				}
			}}
		case xformFilter:
			pred := step.fn
			downstream := wrapped
			wrapped = Proc{Name: "procFilterXfRF", Fn: func(callArgs []coretypes.Object) coretypes.Object {
				switch len(callArgs) {
				case 0:
					return call0(downstream)
				case 1:
					return downstream.Call(callArgs)
				case 2:
					if corert.ToBool(call1(pred, callArgs[1])) {
						return downstream.Call(callArgs)
					}
					return callArgs[0]
				default:
					coretypes.RuntimePanicArityMinMax(len(callArgs), 0, 2)
					return NIL
				}
			}}
		case xformTake:
			limit := step.n
			downstream := wrapped
			remaining := limit
			wrapped = Proc{Name: "procTakeXfRF", Fn: func(callArgs []coretypes.Object) coretypes.Object {
				switch len(callArgs) {
				case 0:
					return call0(downstream)
				case 1:
					return downstream.Call(callArgs)
				case 2:
					if remaining <= 0 {
						return corert.EnsureReduced(callArgs[0])
					}
					out := downstream.Call(callArgs)
					remaining--
					if remaining <= 0 {
						return corert.EnsureReduced(out)
					}
					return out
				default:
					coretypes.RuntimePanicArityMinMax(len(callArgs), 0, 2)
					return NIL
				}
			}}
		}
	}
	return wrapped
}

func completeReducingFn(rf coretypes.Callable, res coretypes.Object) coretypes.Object {
	return corert.DerefReduced(call1(rf, res))
}

func transduceInternal(xform coretypes.Callable, reducingFnObj coretypes.Object, init coretypes.Object, collObj coretypes.Object) coretypes.Object {
	if xf, ok := xform.(*XForm); ok {
		return transducePipeline(xf, reducingFnObj, init, collObj)
	}
	rfObj := call1(xform, reducingFnObj)
	rf := coretypes.EnsureObjectIsCallable(rfObj, "transduce xform must produce a reducing function, got %s")

	s := coretypes.EnsureObjectIsSeqable(collObj, "Arg of core/transduce must be coretypes.Seqable, got %s").Seq()
	res := init
	for !s.IsEmpty() {
		step := call2(rf, res, s.First())
		if corert.IsReduced(step) {
			res = corert.DerefReduced(step)
			return completeReducingFn(rf, res)
		}
		res = step
		s = s.Rest()
	}
	return completeReducingFn(rf, res)
}

func transducePipeline(xf *XForm, reducingFnObj coretypes.Object, init coretypes.Object, collObj coretypes.Object) coretypes.Object {
	rf := coretypes.EnsureObjectIsCallable(reducingFnObj, "transduce reducing function must be callable, got %s")
	remaining := make([]int, len(xf.steps))
	for i, step := range xf.steps {
		if step.kind == xformTake {
			remaining[i] = step.n
		}
	}
	acc := init
	consume := func(val coretypes.Object) bool {
		keep, stop := true, false
		for i, step := range xf.steps {
			switch step.kind {
			case xformMap:
				val = applyXFormMapStep(step, val)
			case xformFilter:
				keep = applyXFormFilterStep(step, val)
			case xformTake:
				if remaining[i] <= 0 {
					return true
				}
				remaining[i]--
				if remaining[i] == 0 {
					stop = true
				}
			}
			if !keep {
				break
			}
		}
		if keep {
			acc = reduceStepFast(rf, acc, val)
			if corert.IsReduced(acc) {
				acc = corert.DerefReduced(acc)
				return true
			}
		}
		return stop
	}
	if r, ok := collObj.(*IntRange); ok {
		for i := r.start; r.contains(i); i = r.nextOrEnd(i) {
			if consume(coretypes.Int{I: i}) {
				break
			}
		}
	} else {
		seq := coretypes.EnsureObjectIsSeqable(collObj, "transduce collection must be Seqable, got %s").Seq()
		for !seq.IsEmpty() {
			if consume(seq.First()) {
				break
			}
			seq = seq.Rest()
		}
	}
	return completeReducingFn(rf, acc)
}

func applyXFormMapStep(step xformStep, val coretypes.Object) coretypes.Object {
	if step.intrinsic == reducibleSquareInt && coreDependenciesUnchanged(builtinSquareDeps) {
		if iv, ok := val.(coretypes.Int); ok {
			return checkedSquare(iv)
		}
	}
	return call1(step.fn, val)
}

func applyXFormFilterStep(step xformStep, val coretypes.Object) bool {
	if step.intrinsic == reducibleEvenInt && coreDependenciesUnchanged(builtinEvenDeps) {
		if iv, ok := val.(coretypes.Int); ok {
			return iv.I%2 == 0
		}
		return corert.ToBool(call1(step.fn, val))
	}
	return corert.ToBool(call1(step.fn, val))
}

func reduceStepFast(rf coretypes.Callable, acc coretypes.Object, val coretypes.Object) coretypes.Object {
	return reduceStepFastByName(rf, hotReducerName(rf), acc, val)
}

func reduceStepFastByName(rf coretypes.Callable, name string, acc, val coretypes.Object) coretypes.Object {
	// Callers cache only across pure arithmetic; XForm checks after every callback.
	if ai, ok := acc.(coretypes.Int); ok {
		if vi, ok := val.(coretypes.Int); ok {
			if n, ok := checkedReducerInt(hotReducerNameKind(name), ai.I, vi.I); ok {
				return coretypes.Int{I: n}
			}
			switch name {
			case "procAdd":
				return coretypes.IntOps{}.Add(ai, vi)
			case "procMultiply":
				return coretypes.IntOps{}.Multiply(ai, vi)
			}
		}
	}
	return call2(rf, acc, val)
}

func makeMapTransducer(f coretypes.Callable) coretypes.Object {
	step := xformStep{kind: xformMap, fn: f}
	if fn, ok := f.(*Fn); ok && isSquareFnExpr(fn.fnExpr) {
		step.intrinsic = reducibleSquareInt
	}
	return &XForm{steps: []xformStep{step}}
}

func makeFilterTransducer(pred coretypes.Callable) coretypes.Object {
	step := xformStep{kind: xformFilter, fn: pred}
	if canonicalCoreCallable("even?", pred) {
		step.intrinsic = reducibleEvenInt
	}
	return &XForm{steps: []xformStep{step}}
}

func makeTakeTransducer(n int) coretypes.Object {
	if n < 0 {
		n = 0
	}
	return &XForm{steps: []xformStep{{kind: xformTake, n: n}}}
}

func referToUser(sym coretypes.Symbol, vr *Var) {
	userNs := GLOBAL_ENV.FindNamespace(coretypes.MakeSymbol(STRINGS.Intern, "user"))
	if userNs != nil {
		userNs.Refer(sym, vr)
	}
}

func installTransducerCompat() {
	ns := GLOBAL_ENV.CoreNamespace
	if ns == nil {
		return
	}
	if transduceVr := ns.Resolve("transduce"); transduceVr != nil {
		if p, ok := transduceVr.Value.(Proc); ok && p.Name == "procTransduce" && canonicalCoreVar(transduceVr, "transduce") {
			return
		}
	}

	coreVars := []struct {
		name string
		vr   *Var
	}{}
	for _, name := range []string{"map", "filter", "take", "sequence", "comp", "reduce-kv", "reduced", "reduced?", "ensure-reduced", "unreduced", "completing", "transduce", "eduction"} {
		if vr := ns.Resolve(name); vr != nil {
			coreVars = append(coreVars, struct {
				name string
				vr   *Var
			}{name, vr})
		}
	}
	for _, entry := range coreVars {
		if !canonicalCoreVar(entry.vr, entry.name) {
			return
		}
	}

	// Do not install any helpers until the source core is available. The
	// bootstrap generator starts with only native seed Vars.
	mapVr := ns.Resolve("map")
	filterVr := ns.Resolve("filter")
	takeVr := ns.Resolve("take")
	sequenceVr := ns.Resolve("sequence")
	compVr := ns.Resolve("comp")
	if mapVr == nil || filterVr == nil || takeVr == nil || sequenceVr == nil || compVr == nil {
		return
	}

	mapOrig, mapOK := mapVr.Value.(coretypes.Callable)
	filterOrig, filterOK := filterVr.Value.(coretypes.Callable)
	takeOrig, takeOK := takeVr.Value.(coretypes.Callable)
	sequenceOrig, sequenceOK := sequenceVr.Value.(coretypes.Callable)
	compOrig, compOK := compVr.Value.(coretypes.Callable)
	if !mapOK || !filterOK || !takeOK || !sequenceOK || !compOK {
		return
	}

	// Fix reduce-kv to handle nil coll (returns init)
	rkvVr := ns.Resolve("reduce-kv")
	if rkvVr != nil {
		origRKV, ok := rkvVr.Value.(coretypes.Callable)
		if ok {
			rkvVr.Value = Proc{Name: "procReduceKvNilSafe", Fn: func(args []coretypes.Object) coretypes.Object {
				if len(args) >= 3 {
					coll := args[2]
					if coll == nil {
						return args[1]
					}
					if _, ok := coll.(Nil); ok {
						return args[1]
					}
				}
				return origRKV.Call(args)
			}}
		}
		registerBuiltinCompat(rkvVr)
	}

	// reduced — wraps value in Reduced box
	reducedVr := ns.Intern(coretypes.MakeSymbol(STRINGS.Intern, "reduced"))
	reducedVr.Value = Proc{Name: "procReduced", Fn: func(args []coretypes.Object) coretypes.Object {
		runtimeCheckArity(args, 1, 1)
		return corert.MakeReduced(args[0])
	}}
	registerBuiltinCompat(reducedVr)
	referToUser(coretypes.MakeSymbol(STRINGS.Intern, "reduced"), reducedVr)

	// reduced? — type check, no map lookup
	reducedQVr := ns.Intern(coretypes.MakeSymbol(STRINGS.Intern, "reduced?"))
	reducedQVr.Value = Proc{Name: "procReducedQ", Fn: func(args []coretypes.Object) coretypes.Object {
		runtimeCheckArity(args, 1, 1)
		return coretypes.MakeBoolean(corert.IsReduced(args[0]))
	}}
	registerBuiltinCompat(reducedQVr)
	referToUser(coretypes.MakeSymbol(STRINGS.Intern, "reduced?"), reducedQVr)

	// ensure-reduced
	ensureReducedVr := ns.Intern(coretypes.MakeSymbol(STRINGS.Intern, "ensure-reduced"))
	ensureReducedVr.Value = Proc{Name: "procEnsureReduced", Fn: func(args []coretypes.Object) coretypes.Object {
		runtimeCheckArity(args, 1, 1)
		return corert.EnsureReduced(args[0])
	}}
	registerBuiltinCompat(ensureReducedVr)
	referToUser(coretypes.MakeSymbol(STRINGS.Intern, "ensure-reduced"), ensureReducedVr)

	// unreduced — deref a Reduced box (identity if not reduced)
	unreducedVr := ns.Intern(coretypes.MakeSymbol(STRINGS.Intern, "unreduced"))
	unreducedVr.Value = Proc{Name: "procUnreduced", Fn: func(args []coretypes.Object) coretypes.Object {
		runtimeCheckArity(args, 1, 1)
		return corert.DerefReduced(args[0])
	}}
	registerBuiltinCompat(unreducedVr)
	referToUser(coretypes.MakeSymbol(STRINGS.Intern, "unreduced"), unreducedVr)

	// completing — wraps a reducing fn with optional completion step
	completingVr := ns.Intern(coretypes.MakeSymbol(STRINGS.Intern, "completing"))
	completingVr.Value = Proc{Name: "procCompleting", Fn: func(args []coretypes.Object) coretypes.Object {
		if len(args) != 1 && len(args) != 2 {
			coretypes.RuntimePanicArityMinMax(len(args), 1, 2)
		}
		f := coretypes.EnsureArgIsCallable(args, 0)
		var cf coretypes.Callable
		if len(args) == 2 {
			cf = coretypes.EnsureArgIsCallable(args, 1)
		} else {
			cf = Proc{Name: "procCompletingIdentity", Fn: func(callArgs []coretypes.Object) coretypes.Object {
				runtimeCheckArity(callArgs, 1, 1)
				return callArgs[0]
			}}
		}
		return Proc{Name: "procCompletingRF", Fn: func(callArgs []coretypes.Object) coretypes.Object {
			switch len(callArgs) {
			case 0:
				return f.Call(nil)
			case 1:
				return cf.Call(callArgs)
			case 2:
				return f.Call(callArgs)
			default:
				coretypes.RuntimePanicArityMinMax(len(callArgs), 0, 2)
				return NIL
			}
		}}
	}}
	registerBuiltinCompat(completingVr)
	referToUser(coretypes.MakeSymbol(STRINGS.Intern, "completing"), completingVr)

	// map transducer arity: (map f) returns a transducer
	mapVr.Value = Proc{Name: "procMapXfCompat", Fn: func(args []coretypes.Object) coretypes.Object {
		if len(args) == 1 {
			f := coretypes.EnsureArgIsCallable(args, 0)
			return makeMapTransducer(f)
		}
		return mapOrig.Call(args)
	}}

	// filter transducer arity: (filter pred) returns a transducer
	filterVr.Value = Proc{Name: "procFilterXfCompat", Fn: func(args []coretypes.Object) coretypes.Object {
		if len(args) == 1 {
			pred := coretypes.EnsureArgIsCallable(args, 0)
			return makeFilterTransducer(pred)
		}
		return filterOrig.Call(args)
	}}

	// take transducer arity: (take n) returns a transducer when used with transduce
	takeVr.Value = Proc{Name: "procTakeXfCompat", Fn: func(args []coretypes.Object) coretypes.Object {
		if len(args) == 1 {
			n := coretypes.EnsureArgIsNumber(args, 0).Int().I
			return makeTakeTransducer(n)
		}
		return takeOrig.Call(args)
	}}

	// comp of internal xforms returns a fused pipeline.
	compVr.Value = Proc{Name: "procCompXfCompat", Fn: func(args []coretypes.Object) coretypes.Object {
		if len(args) > 0 {
			steps := make([]xformStep, 0)
			for _, arg := range args {
				xf, ok := arg.(*XForm)
				if !ok {
					return compOrig.Call(args)
				}
				steps = append(steps, xf.steps...)
			}
			return &XForm{steps: steps}
		}
		return compOrig.Call(args)
	}}

	for _, v := range []*Var{mapVr, filterVr, takeVr, compVr} {
		registerBuiltinCompat(v)
	}

	// transduce — full 3 and 4-arity support
	transduceProc := Proc{Name: "procTransduce", Fn: func(args []coretypes.Object) coretypes.Object {
		if len(args) != 3 && len(args) != 4 {
			coretypes.RuntimePanicArityMinMax(len(args), 3, 4)
		}

		xform := coretypes.EnsureArgIsCallable(args, 0)
		reducingFnObj := args[1]
		f := coretypes.EnsureArgIsCallable(args, 1)

		var init coretypes.Object
		var collObj coretypes.Object
		if len(args) == 4 {
			init = args[2]
			collObj = args[3]
		} else {
			init = f.Call(nil)
			collObj = args[2]
		}

		return transduceInternal(xform, reducingFnObj, init, collObj)
	}}
	transduceVr := ns.Intern(coretypes.MakeSymbol(STRINGS.Intern, "transduce"))
	transduceVr.Value = transduceProc
	registerBuiltinCompat(transduceVr)
	referToUser(coretypes.MakeSymbol(STRINGS.Intern, "transduce"), transduceVr)

	// eduction — materializes transducer pipeline into a vector
	eductionVr := ns.Intern(coretypes.MakeSymbol(STRINGS.Intern, "eduction"))
	eductionVr.Value = Proc{Name: "procEduction", Fn: func(args []coretypes.Object) coretypes.Object {
		if len(args) < 2 {
			coretypes.RuntimePanicArityMinMax(len(args), 2, 999)
		}
		collObj := args[len(args)-1]
		var xformObj coretypes.Object
		if len(args) == 2 {
			xformObj = args[0]
		} else {
			compVr := ns.Resolve("comp")
			if compVr == nil {
				panic(coretypes.RuntimeError("Unable to resolve core/comp for eduction"))
			}
			compFn := coretypes.EnsureObjectIsCallable(compVr.Value, "comp must be callable, got %s")
			xformObj = compFn.Call(args[:len(args)-1])
		}
		xform := coretypes.EnsureObjectIsCallable(xformObj, "eduction expected callable xform, got %s")

		conjRF := Proc{Name: "procEductionConjRF", Fn: func(callArgs []coretypes.Object) coretypes.Object {
			switch len(callArgs) {
			case 0:
				return corecollections.EmptyArrayVector()
			case 1:
				return callArgs[0]
			case 2:
				acc, ok := callArgs[0].(coretypes.Conjable)
				if !ok {
					panic(FailArg(callArgs[0], "coretypes.Conjable", 0))
				}
				return acc.Conj(callArgs[1]).(coretypes.Object)
			default:
				coretypes.RuntimePanicArityMinMax(len(callArgs), 0, 2)
				return NIL
			}
		}}

		return transduceInternal(xform, conjRF, corecollections.EmptyArrayVector(), collObj)
	}}
	registerBuiltinCompat(eductionVr)
	if eductionVr.Meta == nil {
		eductionVr.Meta = MakeMeta(nil, "", "42.12.6")
	}
	eductionVr.Meta = eductionVr.Meta.Assoc(KEYWORDS.doc, coretypes.MakeString("Eagerly applies the transducer(s) to coll and returns a materialized vector. Repeated traversal reuses the results; unbounded inputs require a terminating transducer.")).(coretypes.Map)
	referToUser(coretypes.MakeSymbol(STRINGS.Intern, "eduction"), eductionVr)

	if sequenceVr.Meta == nil {
		sequenceVr.Meta = MakeMeta(nil, "", "1.0")
	}
	sequenceVr.Meta = sequenceVr.Meta.Assoc(KEYWORDS.doc, coretypes.MakeString("(sequence coll) returns a sequence without forcing a lazy coll. (sequence xform coll) eagerly applies xform and returns a sequence of the materialized result; an unbounded input requires a terminating transducer.")).(coretypes.Map)

	// sequence 2-arity eagerly transforms, then returns a sequence of the result.
	sequenceVr.Value = Proc{Name: "procSequenceCompat", Fn: func(args []coretypes.Object) coretypes.Object {
		if len(args) == 2 {
			res := eductionVr.Value.(coretypes.Callable).Call(args)
			if s, ok := res.(coretypes.Seqable); ok {
				return s.Seq()
			}
			return NIL
		}
		return sequenceOrig.Call(args)
	}}
	registerBuiltinCompat(sequenceVr)
}
