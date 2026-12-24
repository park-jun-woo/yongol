//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what fieldFindings — 객체 리터럴 항목마다 객체 속성 스키마의 같은 이름 속성과 값을 맞춘다(없는 속성은 건너뛴다)
package oatg

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// fieldFindings matches each field of an object literal written at name
// in the response do a with the property of the same name (fold) of the
// object schema dst, allOf parts included (valueFindings). A field dst
// does not declare is skipped.
func fieldFindings(a answer, name string, items []ast.DoArg, dst *openapi3.Schema) []finding {
	props := allProps(dst)
	var out []finding
	for _, it := range items {
		out = append(out, valueFindings(a, name+"."+it.Name, it, propNamed(props, it.Name))...)
	}
	return out
}
