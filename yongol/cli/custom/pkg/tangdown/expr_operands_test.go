//go:build ignore

// 지울 파일: tangdown가 조건식 규칙 문법(비교·논리·경로·한정사·값 호출)을 걷어내 조건식이 없다(2026-12-05, tangdown 1f9ccca). 규칙의 원자 판정은 호스트 규칙 함수가 한다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what exprOperands — 비교의 좌우변(Field는 한 단계 경로), 존재 원천, 그 밖은 nil인지 본다
package tangdown

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestExprOperands(t *testing.T) {
	lhs := ast.Path{Steps: []string{"me", "id"}}
	rhs := ast.Call{Fn: ast.Ref{Alias: "외부", Name: "Id"}}
	if got := exprOperands(ast.Compare{Lhs: lhs, Op: "==", Rhs: rhs}); !reflect.DeepEqual(got, []ast.Operand{lhs, rhs}) {
		t.Errorf("lhs/rhs: got %+v", got)
	}
	want := []ast.Operand{ast.Path{Steps: []string{"status"}}}
	if got := exprOperands(ast.Compare{Field: "status", Op: "==", Value: "'x'"}); !reflect.DeepEqual(got, want) {
		t.Errorf("field: got %+v", got)
	}
	if got := exprOperands(ast.Compare{Op: "=="}); got != nil {
		t.Errorf("empty compare: got %+v", got)
	}
	src := ast.Path{Steps: []string{"things"}}
	if got := exprOperands(ast.Exists{Source: src, Binder: "t"}); !reflect.DeepEqual(got, []ast.Operand{src}) {
		t.Errorf("exists: got %+v", got)
	}
	if got := exprOperands(ast.Not{Term: ast.Compare{Field: "a"}}); got != nil {
		t.Errorf("not: got %+v", got)
	}
}
