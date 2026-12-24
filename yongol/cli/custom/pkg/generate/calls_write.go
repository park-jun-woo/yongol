//ff:func feature=generate type=util control=iteration dimension=1
//ff:what callsWrite — 업무 do 문장 중 yongol/model 쓰기 쿼리를 부르는 것이 있는지
package generate

import "github.com/tangine/tangcore/go/pkg/ast"

// callsWrite reports whether a do statement of ep calls, through an alias
// of yongol/model in doc, a query in writes.
func callsWrite(doc *ast.Document, ep ast.Endpoint, writes map[string]bool) bool {
	model := map[string]bool{}
	for _, s := range doc.Sees {
		model[s.Alias] = s.Package == "yongol/model"
	}
	for _, e := range ep.Execs {
		if e.Func != nil && model[e.Func.Alias] && writes[e.Func.Name] {
			return true
		}
	}
	return false
}
