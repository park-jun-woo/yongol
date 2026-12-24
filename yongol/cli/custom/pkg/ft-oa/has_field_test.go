//ff:func feature=ftoa type=test control=sequence
//ff:what hasField — 적힌 필드만 참
package ftoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestHasField(t *testing.T) {
	o := &openapi3.Origin{Fields: openapi3.FieldLocations{{Line: 3, Name: "security"}}}
	if !hasField(o, "security") || hasField(o, "operationId") || hasField(&openapi3.Origin{}, "security") {
		t.Fatal("hasField")
	}
}
