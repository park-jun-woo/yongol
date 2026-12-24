//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what argKeys — do 인자(또는 객체 리터럴 항목)의 이름을 본문 키로, 값 인자·이름 위치와 함께 순서대로
package oatg

import "github.com/tangine/tangcore/go/pkg/ast"

// argKeys returns the names of args (do arguments or the fields of an
// object literal) as body keys with their arguments, in source order,
// each at its name in the document at path (the statement e when the
// name is not recorded).
func argKeys(path string, args []ast.DoArg, e ast.Exec) []key {
	var out []key
	for _, a := range args {
		out = append(out, key{Name: a.Name, Arg: a, Pos: spanPos(path, a.NameSpan, e)})
	}
	return out
}
