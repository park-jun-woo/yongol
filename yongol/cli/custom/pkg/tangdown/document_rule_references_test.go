//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.ruleReferences — 규칙 인자 블록의 맥락 참조(한 단계·두 단계)와 근거를 모으고 리터럴·중첩 값 인자는 빼는지 본다
package tangdown

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentRuleReferences(t *testing.T) {
	d := &Document{Kind: KindResource, AST: &ast.Document{Subject: "things"}}
	r := ast.InlineRule{
		Name:  "주인",
		Using: &ast.Ref{Alias: "정책", Name: "IsOwner"},
		Args: []ast.DoArg{
			{Name: "user", Kind: ast.CtxArg, Value: "current-claim"},
			{Name: "user-id", Kind: ast.CtxArg, Value: "current-claim", Sub: "id"},
			{Name: "resource-owner", Kind: ast.CtxArg, Value: "things", Sub: "owner_id"},
			{Name: "note", Kind: ast.StringArg, Value: "x"},
			{Name: "nested", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "a", Kind: ast.CtxArg, Value: "inner"}}},
		},
		Grounds: []string{"근거"},
		Line:    9,
	}
	got := d.ruleReferences(r)
	var parts []string
	for _, ref := range got {
		if ref.Owner != "주인" || ref.Pos.Line != 9 {
			t.Errorf("bad owner/line: %+v", ref)
		}
		parts = append(parts, ref.Site+":"+strings.Join(ref.Steps, "."))
	}
	if s := strings.Join(parts, " "); s != "rule:current-claim rule:current-claim.id rule:things.owner_id ground:근거" {
		t.Errorf("got %q", s)
	}
}
