//ff:func feature=oatg type=util control=sequence
//ff:what rejectOf — do 문이 tangstd errors의 Response이고 code가 숫자 리터럴이면 거절 do로 펼친다(아니면 거짓)
package oatg

import (
	"strconv"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// rejectOf flattens b when it is a do of the tangstd errors function
// Response whose code argument is a number literal, at that literal. Any
// other do, or a code read from the context, gives false.
func rejectOf(b boundExec) (reject, bool) {
	if b.Package != errorsPackage || b.Exec.Func.Name != "Response" {
		return reject{}, false
	}
	c, ok := argNamed(b.Exec.Args, "code")
	n, err := strconv.Atoi(c.Value)
	if !ok || c.Kind != ast.NumberArg || err != nil {
		return reject{}, false
	}
	return reject{Op: b.Op, Code: n, Pos: spanPos(b.Doc.Path, c.ValueSpan, b.Exec)}, true
}
