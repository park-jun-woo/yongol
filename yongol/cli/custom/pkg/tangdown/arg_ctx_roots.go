//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what argCtxRoots — 인자 목록(객체·배열 안까지)이 읽는 맥락 루트 키들
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// argCtxRoots returns the root key of every context read in args, the
// fields of object arguments and the elements of array arguments
// included ({payload: {id: 맥락["a"]["id"]}} reads a), in source order.
func argCtxRoots(args []ast.DoArg) []string {
	var out []string
	for _, a := range args {
		if a.Kind == ast.CtxArg {
			out = append(out, a.Value)
			continue
		}
		out = append(out, argCtxRoots(a.Items)...)
	}
	return out
}
