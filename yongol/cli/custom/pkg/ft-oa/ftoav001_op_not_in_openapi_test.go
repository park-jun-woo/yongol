//ff:func feature=ftoa type=test control=sequence
//ff:what FTOAV-001 — app OpenAPI에 operationId가 없는 op만, op 키 위치로. 빈 op 이름은 건너뛴다
package ftoa

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFtoav001OpNotInOpenAPI(t *testing.T) {
	at := diagnostic.Pos{File: "features.yaml", Line: 7, Col: 9}
	in := &input{
		Ops:        []featureOp{{ID: "A"}, {ID: "B", At: at}, {ID: ""}},
		Operations: []operation{{App: "shop", ID: "A"}, {ID: ""}},
	}
	got := ftoav001OpNotInOpenAPI(in)
	if len(got) != 1 || got[0].Pos != at || got[0].Message != `features op "B" has no OpenAPI operation with that operationId` {
		t.Fatalf("fire: %+v", got)
	}
	in.Operations = append(in.Operations, operation{ID: "B"})
	if got := ftoav001OpNotInOpenAPI(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
