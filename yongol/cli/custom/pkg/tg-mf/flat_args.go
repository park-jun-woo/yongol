//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what flatArgs — 인자 목록을 객체 필드·배열 원소까지 펼친다(깊이 우선, 원문 순)
package tgmf

import "github.com/tangine/tangcore/go/pkg/ast"

// flatArgs returns args and, after each object or array argument, its
// items, recursively, each with path, line and col.
func flatArgs(args []ast.DoArg, path string, line, col int) []argAt {
	var out []argAt
	for _, a := range args {
		out = append(out, argAt{Arg: a, Path: path, Line: line, Col: col})
		out = append(out, flatArgs(a.Items, path, line, col)...)
	}
	return out
}
