//ff:func feature=ftoa type=test control=sequence
//ff:what publicMismatch — public 쪽은 public 키 위치를, 비공개 쪽은 op 키 위치를 메시지에 넣고, 진단은 operation security 자리
package ftoa

import (
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPublicMismatch(t *testing.T) {
	op := &openapi3.Operation{Origin: &openapi3.Origin{Key: &openapi3.Location{File: "a.yaml", Line: 4, Column: 5}, Fields: openapi3.FieldLocations{{File: "a.yaml", Line: 6, Column: 7, Name: "security"}}}}
	o := operation{Method: "GET", Route: "/a", ID: "A", Op: op}
	f := featureOp{ID: "A", Public: true, At: diagnostic.Pos{File: "f.yaml", Line: 2, Col: 9}, PublicAt: diagnostic.Pos{File: "f.yaml", Line: 5, Col: 9}}
	got := publicMismatch(o, f)
	if got.Pos.Line != 6 || !strings.Contains(got.Message, "public: true (f.yaml:5:9)") || !strings.Contains(got.Advice, "security: []") {
		t.Errorf("public: %+v", got)
	}
	f.Public = false
	got = publicMismatch(o, f)
	if got.Pos.Line != 6 || !strings.Contains(got.Message, `op "A" (f.yaml:2:9) is not public`) || !strings.Contains(got.Advice, "public: true") {
		t.Errorf("private: %+v", got)
	}
}
