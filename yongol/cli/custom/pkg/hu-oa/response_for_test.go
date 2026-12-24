//ff:func feature=huoa type=test control=sequence
//ff:what responseFor — 정확한 상태, NXX 범위, default 순으로 찾고 없으면 nil
package huoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestResponseFor(t *testing.T) {
	ops := testOps(t)
	create, latest, get := ops[1].Op, ops[2].Op, ops[3].Op
	if responseFor(get, 404) == nil || responseFor(get, 401) != nil {
		t.Fatal("exact")
	}
	if responseFor(create, 422) == nil || responseFor(create, 200) != nil {
		t.Fatal("range")
	}
	if responseFor(latest, 503) == nil {
		t.Fatal("default")
	}
	if responseFor(&openapi3.Operation{}, 200) != nil {
		t.Fatal("no responses")
	}
}
