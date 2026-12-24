//ff:func feature=oatg type=test control=sequence
//ff:what elemFindings — 원소마다 items 스키마와 맞추고 이름에 번호를 붙인다
package oatg

import (
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestElemFindings(t *testing.T) {
	a := answer{Op: &testOps(t)[1], Status: 201}
	items := &openapi3.Schema{Type: &openapi3.Types{"string"}}
	got := elemFindings(a, "tags", []ast.DoArg{{Kind: ast.StringArg, Value: "a"}, {Kind: ast.NumberArg, Value: "2"}}, items)
	if len(got) != 1 || !strings.Contains(got[0].Message, "tags[1] is integer") {
		t.Fatalf("%+v", got)
	}
}
