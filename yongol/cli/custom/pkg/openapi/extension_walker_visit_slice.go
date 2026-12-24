//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what extensionWalker.visitSlice — 슬라이스·배열의 항목마다 내려간다
package openapi

import "reflect"

// visitSlice descends into every item of slice or array v.
func (w *extensionWalker) visitSlice(v reflect.Value) {
	for i := 0; i < v.Len(); i++ {
		w.visit(v.Index(i))
	}
}
