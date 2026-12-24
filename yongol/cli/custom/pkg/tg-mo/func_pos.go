//ff:func feature=tgmo type=util control=sequence
//ff:what funcPos — do 문장이 부른 함수의 위치(모르면 문장 시작)
package tgmo

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// funcPos returns where the function of e is written in the document at
// path, or where e starts. e.Func must not be nil.
func funcPos(path string, e ast.Exec) diagnostic.Pos {
	return spanPos(path, e.Func.Span, e.Line, e.Col)
}
