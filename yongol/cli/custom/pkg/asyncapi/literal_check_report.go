//ff:func feature=asyncapi type=util control=sequence
//ff:what literalCheck.report — 글자 값 하나의 진단을 그 값의 자리에 더한다
package asyncapi

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func (c *literalCheck) report(name string, arg ast.DoArg, problem, advice string) {
	pos, _ := c.exec.At(arg.ValueSpan)
	c.out = append(c.out, crossIssue(pos, c.code, c.op, fmt.Sprintf("the value of %s of message %s %s", name, c.message.Key, problem), advice))
}
