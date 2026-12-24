//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what seeAliases — 문서가 패키지 pkg에 붙인 참조 별칭들
package tgmf

import "github.com/tangine/tangcore/go/pkg/ast"

// seeAliases returns the tangdown:참조 aliases of doc whose path is pkg.
func seeAliases(doc *ast.Document, pkg string) map[string]bool {
	out := map[string]bool{}
	for _, s := range doc.Sees {
		if s.Package == pkg {
			out[s.Alias] = true
		}
	}
	return out
}
