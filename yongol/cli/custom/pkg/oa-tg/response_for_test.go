//ff:func feature=oatg type=test control=sequence
//ff:what responseFor — 정확한 상태, NXX 범위, default 순으로 찾고 없으면 nil
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestResponseFor(t *testing.T) {
	ops := testOps(t)
	create, del, replace := ops[1].Op, ops[2].Op, ops[3].Op
	if responseFor(create, 201) == nil || responseFor(del, 204) != nil {
		t.Fatal("exact")
	}
	if responseFor(create, 409) == nil || responseFor(create, 500) != nil {
		t.Fatal("range")
	}
	if responseFor(replace, 503) == nil {
		t.Fatal("default")
	}
	if responseFor(&openapi3.Operation{}, 200) != nil {
		t.Fatal("no responses")
	}
}
