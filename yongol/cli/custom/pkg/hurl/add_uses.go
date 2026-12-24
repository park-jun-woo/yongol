//ff:func feature=hurl type=util control=selection
//ff:what addUses — 모델 값을 재귀로 걸으며 자리표시자 변수 이름과 variable 질의 이름을 모은다
package hurl

import "reflect"

var (
	placeholderType = reflect.TypeFor[Placeholder]()
	queryType       = reflect.TypeFor[Query]()
)

// addUses walks v (structs, pointers, slices) and adds to out the name of
// every non-function Placeholder and the literal argument of every
// variable Query. The model holds no maps or cycles.
func addUses(v reflect.Value, out map[string]bool) {
	switch {
	case v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface:
		if !v.IsNil() {
			addUses(v.Elem(), out)
		}
	case v.Kind() == reflect.Slice:
		for i := range v.Len() {
			addUses(v.Index(i), out)
		}
	case v.Kind() == reflect.Struct && v.Type() == placeholderType:
		if p := v.Interface().(Placeholder); !p.Function {
			out[p.Name] = true
		}
	case v.Kind() == reflect.Struct:
		if v.Type() == queryType {
			addQueryUse(v.Interface().(Query), out)
		}
		for i := range v.NumField() {
			addUses(v.Field(i), out)
		}
	}
}
