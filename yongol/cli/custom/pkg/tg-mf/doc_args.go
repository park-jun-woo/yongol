//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what docArgs — 문서의 규칙 인자와 실행 인자 전부(객체·배열 안 항목까지 펼쳐서, 원문 순)
package tgmf

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// docArgs returns every argument of the rules and do statements of d,
// object fields and array elements included (flatArgs), each with the
// statement position.
func docArgs(d *tangdown.Document) []argAt {
	var out []argAt
	for _, r := range d.AST.Rules {
		out = append(out, flatArgs(r.Args, d.Path, r.Line, r.Col)...)
	}
	for _, e := range docExecs(d.AST) {
		out = append(out, flatArgs(e.Args, d.Path, e.Line, e.Col)...)
	}
	return out
}
