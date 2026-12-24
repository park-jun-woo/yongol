//ff:func feature=oatg type=test control=sequence
//ff:what fieldFindings — 속성 이름(fold)으로 맞추고 없는 속성은 건너뛴다
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestFieldFindings(t *testing.T) {
	a := answer{Op: &testOps(t)[1], Status: 201}
	obj := &openapi3.Schema{Properties: openapi3.Schemas{"at_date": {Value: &openapi3.Schema{Type: &openapi3.Types{"string"}, Format: "date"}}}}
	items := []ast.DoArg{{Name: "at-date", Kind: ast.StringArg, Value: "soon"}, {Name: "other", Kind: ast.NumberArg, Value: "1"}}
	if got := fieldFindings(a, "o", items, obj); len(got) != 1 || got[0].Message == "" {
		t.Fatalf("%+v", got)
	}
}
