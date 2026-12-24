//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what literalCheck.elements — 배열로 적은 값의 원소마다 items 스키마와 대조(자리마다 다른 items 목록은 보지 않는다)
package asyncapi

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func (c *literalCheck) elements(name string, arg ast.DoArg, items any) {
	if arg.Kind != ast.ArrayArg {
		return
	}
	for i, el := range arg.Items {
		c.value(fmt.Sprintf("%s[%d]", name, i), el, items)
	}
}
