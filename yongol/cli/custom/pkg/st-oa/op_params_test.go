//ff:func feature=stoa type=test control=sequence
//ff:what opParams — 경로 항목 파라미터 + operation 파라미터, 같은 이름·위치는 operation 것, 풀리지 않은 것은 뺀다
package stoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestOpParams(t *testing.T) {
	itemID, opID := openapi3.NewPathParameter("id"), openapi3.NewPathParameter("id")
	page := openapi3.NewQueryParameter("id")
	op := openapi3.NewOperation()
	op.AddParameter(opID)
	op.AddParameter(page)
	op.Parameters = append(op.Parameters, &openapi3.ParameterRef{Ref: "#/x"})
	item := &openapi3.PathItem{Parameters: openapi3.Parameters{{Value: itemID}}}
	got := opParams(operation{Op: op, Item: item})
	if len(got) != 2 || got[0] != opID || got[1] != page {
		t.Fatalf("%v", got)
	}
	if got := opParams(operation{Op: op}); len(got) != 2 {
		t.Fatalf("no item: %v", got)
	}
}
