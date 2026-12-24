//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what extensionWalker.visitStruct — 구조체의 확장을 검사하고 공개 필드로 내려간다
package openapi

import "reflect"

// visitStruct checks the struct's own Extensions, then descends into its
// exported fields. Extensions values are the author's free JSON and Origin
// is position data; neither holds elements.
func (w *extensionWalker) visitStruct(v reflect.Value) {
	w.checkExtensions(v)
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() || f.Name == "Extensions" || f.Name == "Origin" {
			continue
		}
		w.visit(v.Field(i))
	}
}
