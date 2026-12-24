//go:build ignore

// 지울 파일: tangdown가 조건식 규칙 문법(비교·논리·경로·한정사·값 호출)을 걷어내 조건식이 없다(2026-12-05, tangdown 1f9ccca). 규칙의 원자 판정은 호스트 규칙 함수가 한다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what flattenExprs — 목록 각 식을 펴서 차례로 잇는지 본다
package tangdown

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestFlattenExprs(t *testing.T) {
	if got := flattenExprs(nil); got != nil {
		t.Errorf("empty: got %v", got)
	}
	a := ast.Compare{Field: "a", Op: "=="}
	b := ast.Compare{Field: "b", Op: "=="}
	n := ast.Not{Term: b}
	want := []ast.Expr{a, n, b}
	if got := flattenExprs([]ast.Expr{a, n}); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
