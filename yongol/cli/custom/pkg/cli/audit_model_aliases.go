//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditModelAliases — 문서가 yongol/model에 붙인 참조 별칭들
package cli

import "github.com/tangine/tangcore/go/pkg/ast"

// auditModelAliases returns the aliases of doc for yongol/model.
func auditModelAliases(doc *ast.Document) map[string]bool {
	out := map[string]bool{}
	for _, s := range doc.Sees {
		if s.Package == "yongol/model" {
			out[s.Alias] = true
		}
	}
	return out
}
