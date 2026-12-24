//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what elemFindings — 배열 리터럴 원소마다 배열 속성의 items 스키마와 값을 맞춘다
package oatg

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// elemFindings matches each element of an array literal written at name
// in the response do a with items, the items schema of the array
// property (valueFindings).
func elemFindings(a answer, name string, elems []ast.DoArg, items *openapi3.Schema) []finding {
	var out []finding
	for i, el := range elems {
		out = append(out, valueFindings(a, fmt.Sprintf("%s[%d]", name, i), el, items)...)
	}
	return out
}
