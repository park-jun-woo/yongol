//ff:func feature=ftoa type=test control=sequence
//ff:what FTOAV-002 — features op에 없는 operationId와 operationId 없는 operation만, 메시지가 둘을 가른다
package ftoa

import (
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestFtoav002OperationNotInFeatures(t *testing.T) {
	op := &openapi3.Operation{}
	in := &input{
		Ops:        []featureOp{{ID: "A"}},
		Operations: []operation{{Method: "GET", Route: "/a", ID: "A", Op: op}, {Method: "GET", Route: "/b", ID: "B", Op: op}, {App: "admin", Method: "POST", Route: "/c", Op: op}},
	}
	got := ftoav002OperationNotInFeatures(in)
	if len(got) != 2 || !strings.Contains(got[0].Message, `GET /b has operationId "B"`) || !strings.Contains(got[1].Message, "POST /c has no operationId") {
		t.Fatalf("fire: %+v", got)
	}
	in.Operations = in.Operations[:1]
	if got := ftoav002OperationNotInFeatures(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
