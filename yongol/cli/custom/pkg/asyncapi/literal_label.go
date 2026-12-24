//ff:func feature=asyncapi type=util control=sequence
//ff:what literalLabel — 메시지에 쓰는 글자 값의 형(문자열은 그 글자와 함께)
package asyncapi

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func literalLabel(a ast.DoArg) string {
	if a.Kind == ast.StringArg {
		return fmt.Sprintf("string literal %q", a.Value)
	}
	return literalType(a)
}
