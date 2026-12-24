//go:build ignore

// 지울 파일: tangdown가 조건식 규칙 문법(비교·논리·경로·한정사·값 호출)을 걷어내 조건식이 없다(2026-12-05, tangdown 1f9ccca). 규칙의 원자 판정은 호스트 규칙 함수가 한다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what flattenExpr — 논리·택일·부정·존재 노드를 앞순서로 펴고 nil은 비우는지 본다
package tangdown

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestFlattenExpr(t *testing.T) {
	if got := flattenExpr(nil); got != nil {
		t.Errorf("nil: got %v", got)
	}
	a := ast.Compare{Field: "a", Op: "=="}
	b := ast.Compare{Field: "b", Op: "=="}
	c := ast.Call{Fn: ast.Ref{Alias: "외부", Name: "Ok"}}
	not := ast.Not{Term: b}
	ex := ast.Exists{Source: ast.Path{Steps: []string{"things"}}, Binder: "t", Cond: c}
	either := ast.Either{Terms: []ast.Expr{not, ex}}
	logic := ast.Logic{Op: "and", Terms: []ast.Expr{a, either}}
	want := []ast.Expr{logic, a, either, not, b, ex, c}
	if got := flattenExpr(logic); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}
