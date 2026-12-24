//ff:func feature=huoa type=test control=sequence
//ff:what hasField — 기록된 필드만 참
package huoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestHasField(t *testing.T) {
	o := &openapi3.Origin{Fields: openapi3.FieldLocations{{Name: "operationId", Line: 3}}}
	if !hasField(o, "operationId") || hasField(o, "security") {
		t.Fatal(o)
	}
}
