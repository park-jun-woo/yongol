//ff:func feature=oatg type=util control=selection
//ff:what valueFindings — 응답 값 하나를 응답 스키마 속성과 맞춘다(객체·배열 리터럴은 항목마다 들어가고, 그 밖은 값 꼴이 맞지 않으면 발견 하나)
package oatg

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// valueFindings matches the value arg, written at name in the response
// do a, with dst, the schema of that property: an object literal for an
// object property is matched field by field (fieldFindings), an array
// literal for an array property element by element (elemFindings);
// otherwise one finding when the value's shape does not fit dst (fits).
// A nil dst (no such property) gives none.
func valueFindings(a answer, name string, arg ast.DoArg, dst *openapi3.Schema) []finding {
	t := schemaType(dst)
	switch {
	case dst == nil:
		return nil
	case arg.Kind == ast.ObjectArg && t == openapi3.TypeObject:
		return fieldFindings(a, name, arg.Items, dst)
	case arg.Kind == ast.ArrayArg && t == openapi3.TypeArray && dst.Items != nil:
		return elemFindings(a, name, arg.Items, dst.Items.Value)
	}
	src := argShape(*a.Op, arg)
	if fits(src, dst) {
		return nil
	}
	return []finding{{Pos: valuePos(a, arg),
		Message: fmt.Sprintf("response value %s is %s, but the %d response schema of %s has %s", name, shapeLabel(src), a.Status, opLabel(*a.Op), schemaLabel(dst)),
		Advice:  "write a value of the schema's type (and format), or fix the property's type in the response schema"}}
}
