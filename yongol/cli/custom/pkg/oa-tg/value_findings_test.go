//ff:func feature=oatg type=test control=sequence
//ff:what valueFindings — 객체 리터럴은 속성마다, 배열 리터럴은 원소마다 들어가고, 스키마가 없으면 없음
package oatg

import (
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestValueFindings(t *testing.T) {
	a := answer{Op: &testOps(t)[1], Status: 201}
	integer := &openapi3.Schema{Type: &openapi3.Types{"integer"}}
	obj := &openapi3.Schema{Type: &openapi3.Types{"object"}, Properties: openapi3.Schemas{"n": {Value: integer}}}
	arr := &openapi3.Schema{Type: &openapi3.Types{"array"}, Items: &openapi3.SchemaRef{Value: obj}}
	val := ast.DoArg{Kind: ast.ArrayArg, Items: []ast.DoArg{
		{Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "1"}}},
		{Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "n", Kind: ast.BoolArg, Value: "true"}, {Name: "x", Kind: ast.BoolArg}}},
	}}
	got := valueFindings(a, "list", val, arr)
	if len(got) != 1 || !strings.Contains(got[0].Message, "response value list[1].n is boolean") {
		t.Fatalf("%+v", got)
	}
	if valueFindings(a, "x", ast.DoArg{Kind: ast.BoolArg}, nil) != nil {
		t.Error("nil schema")
	}
	if got := valueFindings(a, "o", ast.DoArg{Kind: ast.ObjectArg}, integer); len(got) != 1 || !strings.Contains(got[0].Message, "is object") {
		t.Errorf("object for integer: %+v", got)
	}
}
