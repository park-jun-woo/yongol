//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what flatArgs — 인자 목록을 객체·배열 안쪽 항목까지 한 줄로 편다(적힌 순서)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// flatArgs lists args and, after each object or array argument, the
// fields or elements written in it, at every depth.
func flatArgs(args []ast.DoArg) []ast.DoArg {
	var out []ast.DoArg
	for _, a := range args {
		out = append(append(out, a), flatArgs(a.Items)...)
	}
	return out
}
