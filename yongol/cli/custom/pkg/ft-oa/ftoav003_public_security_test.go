//ff:func feature=ftoa type=test control=sequence
//ff:what FTOAV-003 — 이름이 맞는 짝에서 public과 익명 여부가 다를 때만(두 방향), 짝 없는 쪽은 건너뛴다
package ftoa

import (
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestFtoav003PublicSecurity(t *testing.T) {
	op := &openapi3.Operation{}
	in := &input{
		Ops: []featureOp{{ID: "Pub", Public: true}, {ID: "Priv"}, {ID: "OkPub", Public: true}, {ID: "OkPriv"}},
		Operations: []operation{
			{Method: "GET", Route: "/pub", ID: "Pub", Op: op},
			{Method: "GET", Route: "/priv", ID: "Priv", Op: op, Anonymous: true},
			{ID: "OkPub", Op: op, Anonymous: true},
			{ID: "OkPriv", Op: op},
			{ID: "Other", Op: op, Anonymous: true},
			{ID: "", Op: op, Anonymous: true},
		},
	}
	got := ftoav003PublicSecurity(in)
	if len(got) != 2 || !strings.Contains(got[0].Message, `"Pub" is public: true`) || !strings.Contains(got[1].Message, "GET /priv needs no security") {
		t.Fatalf("fire: %+v", got)
	}
	in.Operations = in.Operations[2:]
	if got := ftoav003PublicSecurity(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
