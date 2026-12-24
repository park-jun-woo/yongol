//ff:func feature=stoa type=test control=sequence
//ff:what overridden — 뒤에 같은 이름·위치가 있으면 참, 위치가 다르거나 풀리지 않은 것은 거짓
package stoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestOverridden(t *testing.T) {
	p := openapi3.NewPathParameter("id")
	if !overridden(openapi3.Parameters{{Value: openapi3.NewPathParameter("id")}}, p) {
		t.Fatal("same")
	}
	if overridden(openapi3.Parameters{{Value: openapi3.NewQueryParameter("id")}, {Ref: "#/x"}}, p) {
		t.Fatal("other location")
	}
}
