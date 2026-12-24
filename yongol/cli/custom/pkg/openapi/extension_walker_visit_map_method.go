//ff:func feature=openapi type=parser control=sequence
//ff:what extensionWalker.visitMapMethod — Map() 메서드가 있는 요소(Paths 등)는 그 결과로 내려간다
package openapi

import "reflect"

// visitMapMethod enters the entries of Paths, Responses and Callback,
// which keep them in an unexported map behind a Map() method.
func (w *extensionWalker) visitMapMethod(v reflect.Value) {
	m := v.MethodByName("Map")
	if !m.IsValid() || m.Type().NumIn() != 0 || m.Type().NumOut() != 1 {
		return
	}
	w.visit(m.Call(nil)[0])
}
