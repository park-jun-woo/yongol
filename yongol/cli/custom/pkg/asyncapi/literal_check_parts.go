//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what literalCheck.parts — allOf의 조각마다 같은 값을 대조(값은 조각 모두에 맞아야 한다)
package asyncapi

import "github.com/tangine/tangcore/go/pkg/ast"

func (c *literalCheck) parts(name string, arg ast.DoArg, allOf any) {
	list, _ := allOf.([]any)
	for _, part := range list {
		c.value(name, arg, part)
	}
}
