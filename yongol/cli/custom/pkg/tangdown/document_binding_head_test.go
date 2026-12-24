//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.bindingHead — 점 없음·미선언·Go·yongol·사용자 코드·문서 별칭을 가른다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentBindingHead(t *testing.T) {
	d := bindDoc(KindFlow, "op")
	d.AST.Sees = append(d.AST.Sees, ast.See{Alias: "결제", Package: "internal/pay"})
	cases := []struct {
		in, alias, fn string
		ok            bool
	}{
		{"p=a.b", "p=a", "b", false},
		{"그냥", "", "", false},
		{"없는.F", "없는", "F", false},
		{"외부.F", "외부", "F", true},
		{"모델.GetX", "모델", "GetX", true},
		{"자원.F", "자원", "F", false},
		{"결제.Charge", "결제", "Charge", true},
	}
	for _, c := range cases {
		alias, fn, ok := d.bindingHead(c.in)
		if ok != c.ok || (ok && (alias != c.alias || fn != c.fn)) {
			t.Errorf("bindingHead(%q) = %q, %q, %v; want %q, %q, %v", c.in, alias, fn, ok, c.alias, c.fn, c.ok)
		}
	}
}
