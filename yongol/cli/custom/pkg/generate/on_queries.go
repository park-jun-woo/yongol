//ff:func feature=generate type=util control=sequence
//ff:what onQueries — 리시버 타입이 *Queries인지
package generate

import "go/ast"

// onQueries reports whether the receiver type expression is *Queries.
func onQueries(recv ast.Expr) bool {
	star, ok := recv.(*ast.StarExpr)
	if !ok {
		return false
	}
	id, ok := star.X.(*ast.Ident)
	return ok && id.Name == "Queries"
}
