//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what docExecs — 문서의 업무·내부 본문 실행 문장 전부(원문 순). 사안 안에는 실행이 없다
package tgmf

import "github.com/tangine/tangcore/go/pkg/ast"

// docExecs returns every do statement of doc: the endpoint bodies, then
// the internal bodies, each in source order. Cases only judge, so these
// are all the do statements.
func docExecs(doc *ast.Document) []ast.Exec {
	var out []ast.Exec
	for _, e := range doc.Provides {
		out = append(out, e.Execs...)
	}
	for _, in := range doc.Internals {
		out = append(out, in.Execs...)
	}
	return out
}
