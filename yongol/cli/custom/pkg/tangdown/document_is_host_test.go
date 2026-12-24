//ff:func feature=tangdown type=test control=sequence
//ff:what Document.isHost — 함수 없는 do는 아니고, 별칭 경로와 이름(빈 이름은 아무 함수)으로 가린다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentIsHost(t *testing.T) {
	d := &Document{AST: &ast.Document{Sees: []ast.See{{Alias: "큐", Package: pathQueue}}}}
	pub := ast.Exec{Func: &ast.Ref{Alias: "큐", Name: "Publish"}}
	if d.isHost(ast.Exec{}, pathQueue, "") || !d.isHost(pub, pathQueue, "") || !d.isHost(pub, pathQueue, "Publish") || d.isHost(pub, pathQueue, "Other") || d.isHost(pub, pathResponse, "") {
		t.Error("isHost")
	}
}
