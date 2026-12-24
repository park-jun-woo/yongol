//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what docBodies — 문서의 업무·내부 본문마다 실행 문장들(원문 순)
package tgmo

import "github.com/tangine/tangcore/go/pkg/ast"

// docBodies returns the execution statements of every endpoint body, then
// of every internal trigger body, of doc: one slice per body, so a rule
// can look at the statements after one in its own body.
func docBodies(doc *ast.Document) [][]ast.Exec {
	var out [][]ast.Exec
	for _, e := range doc.Provides {
		out = append(out, e.Execs)
	}
	for _, in := range doc.Internals {
		out = append(out, in.Execs)
	}
	return out
}
