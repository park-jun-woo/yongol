//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what bodySchema — 생성 다리가 필드로 푸는 요청 본문 스키마(application/json, 없으면 form-urlencoded), 없으면 nil
package tgmo

import "github.com/getkin/kin-openapi/openapi3"

// bodySchema returns the schema of op's request body the generated
// bridge decodes into fields: application/json, else
// application/x-www-form-urlencoded. Nil when op has no body or neither.
func bodySchema(op *openapi3.Operation) *openapi3.Schema {
	if op.RequestBody == nil || op.RequestBody.Value == nil {
		return nil
	}
	c := op.RequestBody.Value.Content
	for _, mime := range []string{"application/json", "application/x-www-form-urlencoded"} {
		if mt := c.Get(mime); mt != nil && mt.Schema != nil {
			return mt.Schema.Value
		}
	}
	return nil
}
