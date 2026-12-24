//ff:func feature=oatg type=test control=sequence
//ff:what statusKeys — responses 키를 정렬해 돌려주고, responses가 없으면 nil
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestStatusKeys(t *testing.T) {
	ops := testOps(t)
	if got := sprint(statusKeys(ops[1].Op)); got != "[201 202 4XX]" {
		t.Fatalf("%s", got)
	}
	if got := statusKeys(&openapi3.Operation{}); got != nil {
		t.Fatalf("none: %v", got)
	}
}
