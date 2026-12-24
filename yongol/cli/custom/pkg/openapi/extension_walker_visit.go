//ff:func feature=openapi type=parser control=selection
//ff:what extensionWalker.visit — 값의 종류에 따라 포인터·구조체·맵·슬라이스로 내려간다
package openapi

import "reflect"

// visit descends into v. Pointers are followed once each; a type with a
// Map() method (Paths, Responses, Callback keep their entries in an
// unexported map) is entered through that method.
func (w *extensionWalker) visit(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		k := walkKey{addr: v.Pointer(), typ: v.Type()}
		if v.IsNil() || w.seen[k] {
			return
		}
		w.seen[k] = true
		w.visitMapMethod(v)
		w.visit(v.Elem())
	case reflect.Interface:
		w.visit(v.Elem())
	case reflect.Struct:
		w.visitStruct(v)
	case reflect.Map:
		w.visitMap(v)
	case reflect.Slice, reflect.Array:
		w.visitSlice(v)
	}
}
