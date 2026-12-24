//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what itemUses — 객체·배열 리터럴 항목 안(깊이 무관)의 request·query 맥락 값을 op 문서의 읽기로(루트 통째는 빈 이름)
package oatg

import (
	"path"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// itemUses returns the request and query reads among items, the fields
// of an object literal or elements of an array literal of the do b, and
// the literals nested in them: the reads set.References leaves out. A
// whole root has the name "".
func itemUses(b boundExec, items []ast.DoArg) []use {
	var out []use
	for _, a := range items {
		out = append(out, itemUses(b, a.Items)...)
		if a.Kind == ast.CtxArg && isRequestRoot(a.Value) {
			out = append(out, use{Op: b.Op, Kind: b.Doc.Kind, Dir: path.Dir(b.Doc.Path), Site: siteArgument, Name: a.Sub})
		}
	}
	return out
}
