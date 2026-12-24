//ff:func feature=asyncapi type=rule control=sequence
//ff:what literalCheck.value — 값 하나를 그 자리의 스키마와 대조: const가 다르면 그것만, 아니면 형, 맞으면 객체·배열 안쪽으로
package asyncapi

import (
	"fmt"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// value compares arg, written at name, with schema. A context reference
// has no literal type and is not judged.
func (c *literalCheck) value(name string, arg ast.DoArg, schema any) {
	s := c.resolve(schema)
	want, fixed := s["const"]
	if written, ok := literalJSON(arg); fixed && ok {
		if !sameJSON(written, want) {
			c.report(name, arg, fmt.Sprintf("is %s, but the schema has const %s", encode(written), encode(want)), "Write the const value, or leave the property out when it is at the top of the message: generated code fills it")
		}
		return
	}
	if types := schemaTypes(s); !literalFits(arg, types, s["format"]) {
		c.report(name, arg, fmt.Sprintf("is %s, but the schema has %s", literalLabel(arg), typeLabel(types, s["format"])), "Write a value of the schema's type (and format), or fix the property in the payload")
		return
	}
	for _, f := range arg.Items {
		if arg.Kind == ast.ObjectArg {
			c.value(strings.TrimPrefix(name+"."+f.Name, "."), f, propertyKeyed(s, f.Name))
		}
	}
	c.elements(name, arg, s["items"])
	c.parts(name, arg, s["allOf"])
}
