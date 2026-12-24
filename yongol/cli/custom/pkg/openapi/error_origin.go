//ff:func feature=openapi type=parser control=sequence
//ff:what errorOrigin — 검증 오류 값의 Origin(*openapi3.Origin)을 꺼낸다(없으면 nil)
package openapi

import (
	"reflect"

	"github.com/getkin/kin-openapi/openapi3"
)

// errorOrigin returns the Origin of a kin-openapi validation error (a
// pointer to a struct with an Origin field), or nil.
func errorOrigin(err error) *openapi3.Origin {
	v := reflect.ValueOf(err)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return nil
	}
	return structOrigin(v.Elem())
}
