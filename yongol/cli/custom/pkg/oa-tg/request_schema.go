//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what requestSchema — request·query 맥락 이름의 스키마: 매개변수(query는 경로 매개변수 빼고), request면 본문 속성 또는 body(없으면 nil)
package oatg

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// requestSchema returns the schema of the request input name (fold) the
// generated bridge fills into the root request (withPath true) or query
// of o: a parameter of the path item or of o (query holds no path
// parameter), else for request a property of the object body or the body
// itself under the name body. Nil when none matches.
func requestSchema(o operation, withPath bool, name string) *openapi3.Schema {
	refs := o.Op.Parameters
	if o.Item != nil {
		refs = slices.Concat(o.Item.Parameters, refs)
	}
	for _, p := range refs {
		if p != nil && p.Value != nil && p.Value.Schema != nil && (withPath || p.Value.In != "path") && fold(p.Value.Name) == fold(name) {
			return p.Value.Schema.Value
		}
	}
	if !withPath {
		return nil
	}
	return bodyInput(bodySchema(o.Op), name)
}
