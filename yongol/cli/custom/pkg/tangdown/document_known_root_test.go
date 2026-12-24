//ff:func feature=tangdown type=test control=sequence
//ff:what Document.knownRoot — 자원 문서와 사안 전용 문서는 kebab-case 루트(message 빼고), 흐름 문서는 주어진 루트만 아는지 본다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentKnownRoot(t *testing.T) {
	res := &Document{Kind: KindResource}
	if !res.knownRoot(rootClaim, nil) || !res.knownRoot(rootRequest, nil) || !res.knownRoot("work-items", nil) {
		t.Error("resource: current-claim, request and kebab-case row keys should be known")
	}
	if res.knownRoot("work_items", nil) || res.knownRoot(rootMessage, nil) {
		t.Error("resource: work_items and message should not be known")
	}
	only := &Document{Kind: KindFlow, AST: &ast.Document{}}
	if !only.knownRoot("posts", nil) || only.knownRoot(rootMessage, nil) {
		t.Error("cases-only: kebab-case roots but message should be known")
	}
	flow := &Document{Kind: KindFlow, AST: &ast.Document{Provides: []ast.Endpoint{{Name: "Op"}}}}
	roots := map[string]bool{rootClaim: true, "workflows": true}
	if !flow.knownRoot("workflows", roots) || flow.knownRoot("things", roots) {
		t.Error("flow: only the given roots should be known")
	}
}
