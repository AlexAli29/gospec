package gospec

import "reflect"

// Response branches sharing a media type represent alternatives. Flatten
// only bare unions. A description or constraint on a union must stay local.
func mergeVariants(left, right Object) Object {
	if reflect.DeepEqual(left, right) {
		return left
	}
	var variants []any
	var add func(Object)
	add = func(item Object) {
		if len(item) == 1 {
			switch values := item["anyOf"].(type) {
			case []Object:
				for _, child := range values {
					add(child)
				}
				return
			case []any:
				for _, child := range values {
					add(object(child))
				}
				return
			}
		}
		for _, prev := range variants {
			if reflect.DeepEqual(prev, item) {
				return
			}
		}
		variants = append(variants, item)
	}
	add(left)
	add(right)
	if len(variants) == 1 {
		return object(variants[0])
	}
	return Object{"anyOf": variants}
}
