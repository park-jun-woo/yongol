//ff:func feature=tgmo type=util control=iteration dimension=2
//ff:what operationKinds — operation의 매개변수(경로 항목 것 먼저)·본문 속성으로 request·query 필드 꼴을 만든다
package tgmo

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// operationKinds builds the opKinds of op under path item item, as the
// generated requestMaps fills the roots: every parameter goes to request
// and the non-path ones to query too; the properties of an object body
// (application/json, else form-urlencoded) go to request, and a body of
// another type goes to request as "body".
func operationKinds(item *openapi3.PathItem, op *openapi3.Operation) opKinds {
	out := opKinds{Request: map[string]valueKind{}, Query: map[string]valueKind{}}
	var params openapi3.Parameters
	if item != nil {
		params = item.Parameters
	}
	for _, p := range slices.Concat(params, op.Parameters) {
		if p == nil || p.Value == nil {
			continue
		}
		k := valueUnknown
		if p.Value.Schema != nil {
			k = schemaKind(p.Value.Schema.Value)
		}
		addKind(out.Request, p.Value.Name, k)
		if p.Value.In != openapi3.ParameterInPath {
			addKind(out.Query, p.Value.Name, k)
		}
	}
	body := bodySchema(op)
	if body != nil && body.Type != nil && !body.Type.Is(openapi3.TypeObject) {
		addKind(out.Request, "body", schemaKind(body))
		return out
	}
	if body == nil {
		return out
	}
	for name, ref := range body.Properties {
		addKind(out.Request, name, schemaKind(ref.Value))
	}
	return out
}
