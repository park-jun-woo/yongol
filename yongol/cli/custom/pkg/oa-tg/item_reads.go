//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what itemReads — 객체·배열 리터럴 항목 안(깊이 무관)의 request·query 맥락 인자를 op에 묶는다
package oatg

import "github.com/tangine/tangcore/go/pkg/ast"

// itemReads returns the request and query reads among items, the fields
// of an object literal or elements of an array literal of the do b, and
// the literals nested in them. set.References lists only top-level do
// arguments, so these are the reads it leaves out.
func itemReads(b boundExec, items []ast.DoArg) []read {
	var out []read
	for _, a := range items {
		out = append(out, itemReads(b, a.Items)...)
		if a.Kind == ast.CtxArg && a.Sub != "" && isRequestRoot(a.Value) {
			out = append(out, read{Op: b.Op, Root: a.Value, Name: a.Sub, Pos: spanPos(b.Doc.Path, a.ValueSpan, b.Exec)})
		}
	}
	return out
}
