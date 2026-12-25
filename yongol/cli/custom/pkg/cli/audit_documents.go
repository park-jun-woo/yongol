//ff:func feature=cli type=util control=iteration dimension=2
//ff:what auditDocuments — 모든 app의 파싱된 TANGDOWN 문서 AST(파싱 못 한 문서는 뺀다)
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// auditDocuments returns the AST of every TANGDOWN document of every app
// that parsed.
func auditDocuments(fs *yongol.Fullstack) []*ast.Document {
	var out []*ast.Document
	for _, app := range fs.Apps {
		if app == nil || app.Services == nil {
			continue
		}
		for _, d := range app.Services.Docs {
			if d.AST != nil {
				out = append(out, d.AST)
			}
		}
	}
	return out
}
