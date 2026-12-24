//ff:func feature=openapi type=test control=sequence
//ff:what structOrigin — Origin 필드가 없거나 꺼낼 수 없으면 nil, 아니면 그 값
package openapi

import (
	"reflect"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestStructOrigin(t *testing.T) {
	if structOrigin(reflect.ValueOf(openapi3.Location{})) != nil {
		t.Error("struct without Origin must give nil")
	}
	o := &openapi3.Origin{}
	if structOrigin(reflect.ValueOf(openapi3.Operation{Origin: o})) != o {
		t.Error("Origin not returned")
	}
	hidden := struct{ op openapi3.Operation }{op: openapi3.Operation{Origin: o}}
	if structOrigin(reflect.ValueOf(hidden).Field(0)) != nil {
		t.Error("a value reached through an unexported field must give nil")
	}
}
