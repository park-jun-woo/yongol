//ff:func feature=postgres type=test control=sequence
//ff:what addAnnotationArg — 새 key는 더하고, 같은 key(대소문자 무관하게 이미 소문자화된)를 두 번 주면 첫 값을 두고 진단한다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestAddAnnotationArg(t *testing.T) {
	f := testFile(t, "-- @rename from=x from=y")
	a := annotation{tag: "rename", args: map[string]string{}}
	addAnnotationArg(f, &a, "from", "x", 11)
	if a.args["from"] != "x" || len(f.diags) != 0 {
		t.Fatalf("first: args=%v diags=%v", a.args, f.diags)
	}
	addAnnotationArg(f, &a, "from", "y", 18)
	want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: 19}, Code: schema.CodeAnnotationArgs, Message: "@rename argument from given twice"}
	if a.args["from"] != "x" || len(f.diags) != 1 || !diagnostic.Equal(f.diags[0], filledDiag(want)) {
		t.Errorf("second: args=%v diags=%+v", a.args, f.diags)
	}
}
