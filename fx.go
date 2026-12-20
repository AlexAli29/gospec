package gospec

import (
	"go/ast"
	"go/types"
)

// An Fx option is a description. Only an option consumed by fx.New may
// start construction. Resolve parameters by Go identity on demand.
type fxOption struct {
	kind string
	args []value
}

func (f *frame) fxCall(site *ast.CallExpr, name string, args []value) (value, bool) {
	switch name {
	case "Supply", "Provide", "Invoke", "Options":
		return value{fx: &fxOption{name, args}}, true
	case "New":
	default:
		return value{}, false
	}
	var supplied, providers, invocations []value
	var add func([]value)
	add = func(options []value) {
		for _, v := range options {
			if v.fx == nil {
				continue
			}
			switch v.fx.kind {
			case "Supply":
				supplied = append(supplied, v.fx.args...)
			case "Provide":
				providers = append(providers, v.fx.args...)
			case "Invoke":
				invocations = append(invocations, v.fx.args...)
			case "Options":
				add(v.fx.args)
			}
		}
	}
	add(args)
	visiting := map[types.Type]bool{}
	var arguments func(*types.Signature) ([]value, bool)
	resolve := func(t types.Type) (value, bool) {
		for _, v := range supplied {
			if v.typ != nil && types.Identical(t, v.typ) {
				return v, true
			}
		}
		if visiting[t] {
			return value{}, false
		}
		visiting[t] = true
		defer delete(visiting, t)
		for _, v := range providers {
			if v.typ == nil {
				continue
			}
			sig, ok := v.typ.Underlying().(*types.Signature)
			if !ok || sig.Results().Len() == 0 || !types.Identical(t, sig.Results().At(0).Type()) {
				continue
			}
			params, ok := arguments(sig)
			if !ok {
				break
			}
			obj, ok := f.invoke(site, v, params, nil)
			if !ok {
				break
			}
			if sig.Results().Len() > 1 && len(obj.list) > 0 {
				obj = obj.list[0]
			}
			obj.typ = t
			supplied = append(supplied, obj)
			return obj, true
		}
		return value{}, false
	}
	arguments = func(sig *types.Signature) ([]value, bool) {
		var values []value
		for i := 0; i < sig.Params().Len(); i++ {
			param := sig.Params().At(i)
			v, ok := resolve(param.Type())
			if !ok {
				return nil, false
			}
			values = append(values, v)
		}
		return values, true
	}
	for _, call := range invocations {
		var ok bool
		if call.typ != nil {
			if sig, valid := call.typ.Underlying().(*types.Signature); valid {
				var params []value
				params, ok = arguments(sig)
				if ok {
					_, ok = f.invoke(site, call, params, nil)
				}
			}
		}
		if !ok {
			f.warn("DEPENDENCY", site, "Fx invocation has an unresolved constructor or dependency")
		}
	}
	return value{}, true
}
