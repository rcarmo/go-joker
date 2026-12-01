package core

import (
	corert "github.com/rcarmo/go-joker/v42/core/runtime"
	coretypes "github.com/rcarmo/go-joker/v42/core/types"
)

// ---- reduce_fast.go ----
// reduce_fast.go — coretypes.Seq-walking reduce fallback + IntRange creation at reduce time.

func seqReduceInit(s coretypes.Seq, f coretypes.Callable, init coretypes.Object) coretypes.Object {
	acc := init
	for !s.IsEmpty() {
		acc = call2(f, acc, s.First())
		if corert.IsReduced(acc) {
			return corert.DerefReduced(acc)
		}
		s = s.Rest()
	}
	return acc
}

func seqReduce(s coretypes.Seq, f coretypes.Callable) coretypes.Object {
	if s.IsEmpty() {
		return f.Call(nil)
	}
	acc := s.First()
	s = s.Rest()
	for !s.IsEmpty() {
		acc = call2(f, acc, s.First())
		if corert.IsReduced(acc) {
			return corert.DerefReduced(acc)
		}
		s = s.Rest()
	}
	return acc
}

// ---- map_filter_fast.go ----
// map_filter_fast.go — AST-level fused reducible pipelines.
//
// Recognizes reduce over a map/filter/take pipeline rooted at range and executes
// it in one loop, avoiding lazy seq wrapper churn. This replaces the earlier
// square/even/take/range-only special case with a small general pipeline compiler.

type reducibleStepKind byte

const (
	reducibleMap reducibleStepKind = iota
	reducibleFilter
	reducibleTake
)

type reducibleIntrinsic byte

const (
	reducibleGeneric reducibleIntrinsic = iota
	reducibleSquareInt
	reducibleEvenInt
)

type reducibleStep struct {
	kind      reducibleStepKind
	intrinsic reducibleIntrinsic
	fn        coretypes.Callable
	takeLimit int
}

type reducibleRangePipeline struct {
	start int
	end   int
	step  int
	steps []reducibleStep
}

// Preflight is deliberately effect-free. General user callbacks and effectful
// operands use ordinary lazy collections; only proven pure intrinsic pipelines
// can skip their construction without reordering effects or chunk demand.
func pipelinePureObject(expr Expr, env *LocalEnv) (coretypes.Object, bool) {
	switch e := expr.(type) {
	case *LiteralExpr:
		return e.obj, true
	case *BindingExpr:
		return resolveBinding(env, e.binding), true
	case *VarRefExpr:
		return e.vr.Resolve(), true
	}
	return nil, false
}
func pipelineEligible(expr Expr, env *LocalEnv) bool {
	c, ok := expr.(*CallExpr)
	if !ok {
		return false
	}
	if callableName(c.callable, "range") {
		if len(c.args) < 1 || len(c.args) > 3 {
			return false
		}
		for _, arg := range c.args {
			v, ok := pipelinePureObject(arg, env)
			if !ok {
				return false
			}
			if _, ok := v.(coretypes.Int); !ok {
				return false
			}
		}
		if len(c.args) == 3 {
			v, _ := pipelinePureObject(c.args[2], env)
			if v.(coretypes.Int).I == 0 {
				return false
			}
		}
		return true
	}
	if len(c.args) != 2 {
		return false
	}
	if callableName(c.callable, "map") {
		mapper, ok := c.args[0].(*FnExpr)
		if !ok || !isSquareFnExpr(mapper) {
			return false
		}
	} else if callableName(c.callable, "filter") {
		if !callableName(c.args[0], "even?") {
			return false
		}
	} else if callableName(c.callable, "take") {
		v, ok := pipelinePureObject(c.args[0], env)
		if !ok {
			return false
		}
		if _, ok := v.(coretypes.Int); !ok {
			return false
		}
	} else {
		return false
	}
	return pipelineEligible(c.args[1], env)
}

func evalReducePipelineFast(expr *CallExpr, env *LocalEnv) (coretypes.Object, bool) {
	if (len(expr.args) != 2 && len(expr.args) != 3) || !callableName(expr.callable, "reduce") {
		return nil, false
	}

	if !nativeCoreBindingsUnchanged() || !coreDependenciesUnchanged(builtinEvenDeps) || !coreDependenciesUnchanged(builtinSquareDeps) || !pipelineEligible(expr.args[len(expr.args)-1], env) {
		return nil, false
	}
	reducerObj, pure := pipelinePureObject(expr.args[0], env)
	if !pure {
		return nil, false
	}
	reducer, ok := reducerObj.(coretypes.Callable)
	if !ok || hotReducerName(reducer) == "" {
		return nil, false
	}

	var init coretypes.Object
	var collExpr Expr
	if len(expr.args) == 3 {
		var pure bool
		init, pure = pipelinePureObject(expr.args[1], env)
		if !pure {
			return nil, false
		}
		collExpr = expr.args[2]
	} else {
		collExpr = expr.args[1]
	}

	pipeline, ok := compileReducibleRangePipeline(collExpr, env)
	if !ok || pipeline.step == 0 || len(pipeline.steps) == 0 {
		return nil, false
	}

	if len(expr.args) == 2 {
		return reducePipelineNoInit(reducer, pipeline)
	}
	return reducePipelineInit(reducer, init, pipeline), true
}

func compileReducibleRangePipeline(expr Expr, env *LocalEnv) (reducibleRangePipeline, bool) {
	call, ok := expr.(*CallExpr)
	if !ok {
		return reducibleRangePipeline{}, false
	}

	if callableName(call.callable, "range") {
		start, end, step, ok := evalRangeArgs(call.args, env)
		if !ok || step == 0 {
			return reducibleRangePipeline{}, false
		}
		return reducibleRangePipeline{start: start, end: end, step: step}, true
	}

	if callableName(call.callable, "map") && len(call.args) == 2 {
		inner, ok := compileReducibleRangePipeline(call.args[1], env)
		if !ok {
			return reducibleRangePipeline{}, false
		}
		if isSquareMapperExpr(call.args[0]) {
			inner.steps = append(inner.steps, reducibleStep{kind: reducibleMap, intrinsic: reducibleSquareInt, fn: Eval(call.args[0], env).(coretypes.Callable)})
			return inner, true
		}
		fnObj := Eval(call.args[0], env)
		fn, ok := fnObj.(coretypes.Callable)
		if !ok {
			return reducibleRangePipeline{}, false
		}
		inner.steps = append(inner.steps, reducibleStep{kind: reducibleMap, fn: fn})
		return inner, true
	}

	if callableName(call.callable, "filter") && len(call.args) == 2 {
		inner, ok := compileReducibleRangePipeline(call.args[1], env)
		if !ok {
			return reducibleRangePipeline{}, false
		}
		if callableName(call.args[0], "even?") {
			inner.steps = append(inner.steps, reducibleStep{kind: reducibleFilter, intrinsic: reducibleEvenInt, fn: Eval(call.args[0], env).(coretypes.Callable)})
			return inner, true
		}
		fnObj := Eval(call.args[0], env)
		fn, ok := fnObj.(coretypes.Callable)
		if !ok {
			return reducibleRangePipeline{}, false
		}
		inner.steps = append(inner.steps, reducibleStep{kind: reducibleFilter, fn: fn})
		return inner, true
	}

	if callableName(call.callable, "take") && len(call.args) == 2 {
		inner, ok := compileReducibleRangePipeline(call.args[1], env)
		if !ok {
			return reducibleRangePipeline{}, false
		}
		nObj := Eval(call.args[0], env)
		n, ok := nObj.(coretypes.Int)
		if !ok {
			return reducibleRangePipeline{}, false
		}
		inner.steps = append(inner.steps, reducibleStep{kind: reducibleTake, takeLimit: n.I})
		return inner, true
	}

	return reducibleRangePipeline{}, false
}

func reducePipelineNoInit(reducer coretypes.Callable, p reducibleRangePipeline) (coretypes.Object, bool) {
	if kind := hotReducerFor(reducer); kind != hotReducerNone {
		if result, ok := reducePipelineInt(reducer, kind, nil, p); ok {
			return result, true
		}
	}
	seen := false
	var acc coretypes.Object
	_, stopped := walkReducibleRangePipeline(p, func(v coretypes.Object) bool {
		if !seen {
			acc = v
			seen = true
			return false
		}
		acc = reduceStepFast(reducer, acc, v)
		return corert.IsReduced(acc)
	})
	if !seen {
		return call0(reducer), true
	}
	if stopped && corert.IsReduced(acc) {
		return corert.DerefReduced(acc), true
	}
	return acc, true
}

func reducePipelineInit(reducer coretypes.Callable, init coretypes.Object, p reducibleRangePipeline) coretypes.Object {
	if initial, ok := init.(coretypes.Int); ok {
		if kind := hotReducerFor(reducer); kind != hotReducerNone {
			if result, ok := reducePipelineInt(reducer, kind, &initial.I, p); ok {
				return result
			}
		}
	}
	acc := init
	reducerName := hotReducerName(reducer)
	_, stopped := walkReducibleRangePipeline(p, func(v coretypes.Object) bool {
		acc = reduceStepFastByName(reducer, reducerName, acc, v)
		return corert.IsReduced(acc)
	})
	if stopped && corert.IsReduced(acc) {
		return corert.DerefReduced(acc)
	}
	return acc
}

func pipelineIntEligible(p reducibleRangePipeline) bool {
	for _, step := range p.steps {
		switch step.kind {
		case reducibleMap:
			if step.intrinsic != reducibleSquareInt {
				return false
			}
		case reducibleFilter:
			if step.intrinsic != reducibleEvenInt {
				return false
			}
		case reducibleTake:
		default:
			return false
		}
	}
	return true
}

func applyPipelineObjectSteps(p reducibleRangePipeline, startStep int, v coretypes.Object, takeRemaining []int) (out coretypes.Object, alive, stopped bool) {
	alive = true
	for si := startStep; si < len(p.steps) && alive; si++ {
		step := p.steps[si]
		switch step.kind {
		case reducibleMap:
			if iv, ok := v.(coretypes.Int); ok && step.intrinsic == reducibleSquareInt {
				v = checkedSquare(iv)
			} else {
				v = call1(step.fn, v)
			}
		case reducibleFilter:
			if iv, ok := v.(coretypes.Int); ok && step.intrinsic == reducibleEvenInt {
				alive = iv.I%2 == 0
			} else if !corert.ToBool(call1(step.fn, v)) {
				alive = false
			}
		case reducibleTake:
			if takeRemaining[si] <= 0 {
				return v, false, true
			}
			takeRemaining[si]--
			if takeRemaining[si] == 0 {
				stopped = true
			}
		}
	}
	return v, alive, stopped
}

func walkReducibleRangePipelineState(p reducibleRangePipeline, start int, takeRemaining []int, emit func(coretypes.Object) bool) (emitted int, stopped bool) {
	for i, remaining := range takeRemaining {
		if p.steps[i].kind == reducibleTake && remaining == 0 {
			return 0, true
		}
	}
	for i := start; (p.step > 0 && i < p.end) || (p.step < 0 && i > p.end); i = (&IntRange{end: p.end, step: p.step}).nextOrEnd(i) {
		v, alive, stopAfterCurrent := applyPipelineObjectSteps(p, 0, coretypes.Int{I: i}, takeRemaining)
		if alive {
			emitted++
			if emit(v) {
				return emitted, true
			}
		}
		if stopAfterCurrent {
			return emitted, true
		}
	}
	return emitted, false
}

func reducePipelineInt(reducer coretypes.Callable, kind hotReducerKind, initial *int, p reducibleRangePipeline) (coretypes.Object, bool) {
	if !pipelineIntEligible(p) {
		return nil, false
	}
	takeRemaining := make([]int, len(p.steps))
	for i, step := range p.steps {
		if step.kind == reducibleTake {
			if step.takeLimit <= 0 {
				return func() coretypes.Object {
					if initial != nil {
						return coretypes.Int{I: *initial}
					}
					return call0(reducer)
				}(), true
			}
			takeRemaining[i] = step.takeLimit
		}
	}
	seen := initial != nil
	var acc int
	if initial != nil {
		acc = *initial
	}
	name := hotReducerKindName(kind)
	finishBoxed := func(start int, accObj coretypes.Object) coretypes.Object {
		walkReducibleRangePipelineState(p, start, takeRemaining, func(v coretypes.Object) bool {
			if !seen {
				accObj = v
				seen = true
				return false
			}
			accObj = reduceStepFastByName(reducer, name, accObj, v)
			return corert.IsReduced(accObj)
		})
		if seen {
			return accObj
		}
		return call0(reducer)
	}

	for i := p.start; (p.step > 0 && i < p.end) || (p.step < 0 && i > p.end); i = (&IntRange{end: p.end, step: p.step}).nextOrEnd(i) {
		val := i
		alive := true
		stopAfterCurrent := false
		for si, step := range p.steps {
			if !alive {
				break
			}
			switch step.kind {
			case reducibleFilter:
				alive = val%2 == 0
			case reducibleMap:
				next, ok := checkedReducerInt(hotReducerMultiply, val, val)
				if !ok {
					promoted := coretypes.Object(coretypes.IntOps{}.Multiply(coretypes.Int{I: val}, coretypes.Int{I: val}))
					promoted, currentAlive, currentStopped := applyPipelineObjectSteps(p, si+1, promoted, takeRemaining)
					stopAfterCurrent = stopAfterCurrent || currentStopped
					if currentAlive {
						if !seen {
							seen = true
							if stopAfterCurrent {
								return promoted, true
							}
							return finishBoxed((&IntRange{end: p.end, step: p.step}).nextOrEnd(i), promoted), true
						}
						accObj := reduceStepFastByName(reducer, name, coretypes.Int{I: acc}, promoted)
						if stopAfterCurrent {
							return accObj, true
						}
						return finishBoxed((&IntRange{end: p.end, step: p.step}).nextOrEnd(i), accObj), true
					}
					alive = false
				} else {
					val = next
				}
			case reducibleTake:
				if takeRemaining[si] <= 0 {
					return coretypes.Int{I: acc}, true
				}
				takeRemaining[si]--
				if takeRemaining[si] == 0 {
					stopAfterCurrent = true
				}
			}
		}
		if alive {
			if !seen {
				acc = val
				seen = true
			} else if next, ok := checkedReducerInt(kind, acc, val); ok {
				acc = next
			} else {
				accObj := reduceStepFastByName(reducer, name, coretypes.Int{I: acc}, coretypes.Int{I: val})
				if stopAfterCurrent {
					return accObj, true
				}
				return finishBoxed((&IntRange{end: p.end, step: p.step}).nextOrEnd(i), accObj), true
			}
		}
		if stopAfterCurrent {
			break
		}
	}
	if !seen {
		return call0(reducer), true
	}
	return coretypes.Int{I: acc}, true
}

func walkReducibleRangePipeline(p reducibleRangePipeline, emit func(coretypes.Object) bool) (emitted int, stopped bool) {
	for _, step := range p.steps {
		if step.kind == reducibleTake && step.takeLimit <= 0 {
			return 0, true
		}
	}
	takeRemaining := make([]int, len(p.steps))
	for i, step := range p.steps {
		if step.kind == reducibleTake {
			takeRemaining[i] = step.takeLimit
		}
	}

	for i := p.start; (p.step > 0 && i < p.end) || (p.step < 0 && i > p.end); i = (&IntRange{end: p.end, step: p.step}).nextOrEnd(i) {
		v := coretypes.Object(coretypes.Int{I: i})
		alive := true
		stopAfterCurrent := false

		for si, step := range p.steps {
			if !alive {
				break
			}
			switch step.kind {
			case reducibleMap:
				if step.intrinsic == reducibleSquareInt {
					if iv, ok := v.(coretypes.Int); ok {
						v = checkedSquare(iv)
					} else {
						v = call1(step.fn, v)
					}
				} else {
					v = call1(step.fn, v)
				}
			case reducibleFilter:
				if step.intrinsic == reducibleEvenInt {
					if iv, ok := v.(coretypes.Int); ok {
						alive = iv.I%2 == 0
					} else {
						alive = corert.ToBool(call1(step.fn, v))
					}
				} else if !corert.ToBool(call1(step.fn, v)) {
					alive = false
				}
			case reducibleTake:
				if takeRemaining[si] <= 0 {
					return emitted, true
				}
				takeRemaining[si]--
				if takeRemaining[si] == 0 {
					stopAfterCurrent = true
				}
			}
		}

		if alive {
			emitted++
			if emit(v) {
				return emitted, true
			}
		}
		if stopAfterCurrent {
			return emitted, true
		}
	}
	return emitted, false
}

func isSquareMapperExpr(expr Expr) bool {
	if fn, ok := expr.(*FnExpr); ok {
		return isSquareFnExpr(fn)
	}
	if le, ok := expr.(*LetExpr); ok {
		return isSquareFnExpr(extractFnExpr(le.body))
	}
	return false
}

func extractFnExpr(body []Expr) *FnExpr {
	if len(body) == 0 {
		return nil
	}
	switch e := body[len(body)-1].(type) {
	case *FnExpr:
		return e
	case *LetExpr:
		return extractFnExpr(e.body)
	case *DoExpr:
		return extractFnExpr(e.body)
	}
	return nil
}

func isSquareFnExpr(fn *FnExpr) bool {
	if fn == nil || len(fn.arities) != 1 || fn.variadic != nil {
		return false
	}
	arity := fn.arities[0]
	if len(arity.args) != 1 || len(arity.body) != 1 {
		return false
	}
	call, ok := arity.body[0].(*CallExpr)
	if !ok || len(call.args) != 2 {
		return false
	}
	vref, ok := call.callable.(*VarRefExpr)
	if !ok || coreVarToProcName(vref.vr) != "procMultiply" {
		return false
	}
	pf := guessFnParamFrame(arity.body, 1)
	if pf < 0 {
		pf = 1
	}
	lhs, lok := call.args[0].(*BindingExpr)
	rhs, rok := call.args[1].(*BindingExpr)
	return lok && rok && lhs.binding.frame == pf && rhs.binding.frame == pf && lhs.binding.index == 0 && rhs.binding.index == 0
}

func callableName(expr Expr, name string) bool {
	vref, ok := expr.(*VarRefExpr)
	return ok && canonicalCoreVar(vref.vr, name)
}

func evalRangeArgs(args []Expr, env *LocalEnv) (start, end, step int, ok bool) {
	switch len(args) {
	case 1:
		endObj := Eval(args[0], env)
		endInt, yes := endObj.(coretypes.Int)
		return 0, endInt.I, 1, yes
	case 2:
		startObj := Eval(args[0], env)
		endObj := Eval(args[1], env)
		startInt, sok := startObj.(coretypes.Int)
		endInt, eok := endObj.(coretypes.Int)
		return startInt.I, endInt.I, 1, sok && eok
	case 3:
		startObj := Eval(args[0], env)
		endObj := Eval(args[1], env)
		stepObj := Eval(args[2], env)
		startInt, sok := startObj.(coretypes.Int)
		endInt, eok := endObj.(coretypes.Int)
		stepInt, tok := stepObj.(coretypes.Int)
		return startInt.I, endInt.I, stepInt.I, sok && eok && tok
	}
	return 0, 0, 0, false
}
