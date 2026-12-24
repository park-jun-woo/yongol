//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what bodyNames — docBodies와 같은 순서로 본문마다 업무 이름(내부 본문은 빈 값)
package tgmo

import "github.com/tangine/tangcore/go/pkg/ast"

// bodyNames returns, in docBodies order, the name of every endpoint body
// of doc (its OpenAPI operationId) and "" for every internal trigger
// body.
func bodyNames(doc *ast.Document) []string {
	var out []string
	for _, e := range doc.Provides {
		out = append(out, e.Name)
	}
	for range doc.Internals {
		out = append(out, "")
	}
	return out
}
