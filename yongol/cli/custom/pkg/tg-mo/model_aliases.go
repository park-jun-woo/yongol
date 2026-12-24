//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what modelAliases — 문서가 yongol/model에 붙인 참조 별칭들
package tgmo

import "github.com/tangine/tangcore/go/pkg/ast"

// modelAliases returns the tangdown:참조 aliases of doc whose path is the
// yongol built-in yongol/model.
func modelAliases(doc *ast.Document) map[string]bool {
	out := map[string]bool{}
	for _, s := range doc.Sees {
		if s.Package == "yongol/model" {
			out[s.Alias] = true
		}
	}
	return out
}
