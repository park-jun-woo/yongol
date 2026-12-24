//ff:func feature=tgmo type=util control=iteration dimension=2
//ff:what docCalls — 문서의 do·undo 문장을 yongol/model 여부와 부른 쿼리, 본문과 자리, 업무 이름에 묶는다(run은 뺌)
package tgmo

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// docCalls binds every do and undo statement of doc to its model query
// when its function is on a yongol/model alias, and to its body and index
// there, and to the name of its endpoint. run statements call no function and are left out.
func docCalls(doc *ast.Document, byName map[string]*schema.Query) []call {
	models := modelAliases(doc)
	var out []call
	names := bodyNames(doc)
	for b, body := range docBodies(doc) {
		for i, e := range body {
			if e.Kind == ast.RunExec || e.Func == nil {
				continue
			}
			c := call{Exec: e, Endpoint: names[b], Model: models[e.Func.Alias], Body: body, At: i}
			if c.Model {
				c.Query = byName[e.Func.Name]
			}
			out = append(out, c)
		}
	}
	return out
}
