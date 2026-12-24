//ff:func feature=tangdown type=test control=sequence
//ff:what Set.caseOwners — 파싱된 자원 문서의 사안 이름마다 선언한 문서 이름(흐름 문서·파싱 실패 문서는 빼고, 겹치면 앞 문서)
package tangdown

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestSetCaseOwners(t *testing.T) {
	a := bindDoc(KindResource, "a")
	a.AST.Cases = []ast.Case{{Name: "읽기 권한"}, {Name: "x → y"}}
	b := bindDoc(KindResource, "b")
	b.AST.Cases = []ast.Case{{Name: "읽기 권한"}, {Name: "쓰기 권한"}}
	flow := bindDoc(KindFlow, "Op")
	flow.AST.Cases = []ast.Case{{Name: "흐름 사안"}}
	s := &Set{Docs: []*Document{{Path: "services/broken.md", Kind: KindResource}, a, flow, b}}
	want := map[string]string{caseKey("services", "읽기 권한"): "a", caseKey("services", "x → y"): "a", caseKey("services", "쓰기 권한"): "b"}
	if got := s.caseOwners(); !reflect.DeepEqual(got, want) {
		t.Errorf("caseOwners = %v, want %v", got, want)
	}
}
