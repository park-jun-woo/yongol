//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what extensionWalker.visitMap — 맵의 값마다 내려간다
package openapi

import "reflect"

// visitMap descends into every value of map v.
func (w *extensionWalker) visitMap(v reflect.Value) {
	for it := v.MapRange(); it.Next(); {
		w.visit(it.Value())
	}
}
