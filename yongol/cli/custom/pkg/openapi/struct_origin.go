//ff:func feature=openapi type=parser control=sequence
//ff:what structOrigin — 구조체 값의 Origin 필드(*openapi3.Origin)를 꺼낸다(없으면 nil)
package openapi

import (
	"reflect"

	"github.com/getkin/kin-openapi/openapi3"
)

// structOrigin returns the Origin field of struct v, or nil when it has
// none. Elements and typed validation errors of kin-openapi both carry
// one; reading it by reflection keeps this independent of the exact type
// list, which grows with kin-openapi releases.
func structOrigin(v reflect.Value) *openapi3.Origin {
	f := v.FieldByName("Origin")
	if !f.IsValid() || !f.CanInterface() {
		return nil
	}
	o, _ := f.Interface().(*openapi3.Origin)
	return o
}
