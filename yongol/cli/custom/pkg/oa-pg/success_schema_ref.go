//ff:func feature=oapg type=util control=iteration dimension=1
//ff:what successSchemaRef — operation 성공 응답(정확한 2xx 가운데 가장 작은 것)의 application/json 스키마 참조(없으면 nil)
package oapg

import (
	"strconv"

	"github.com/getkin/kin-openapi/openapi3"
)

// successSchemaRef returns the application/json schema reference of the
// response the generated server answers response.JSON with: the
// smallest exact 2xx status op declares (ranges and default do not
// count). Nil when there is none or it has no JSON body (204, ...).
func successSchemaRef(op *openapi3.Operation) *openapi3.SchemaRef {
	if op.Responses == nil {
		return nil
	}
	rs := op.Responses.Map()
	for _, k := range sortedKeys(rs) {
		if n, err := strconv.Atoi(k); err != nil || n < 200 || n >= 300 {
			continue
		}
		if rs[k] == nil || rs[k].Value == nil {
			return nil
		}
		return jsonSchemaRef(rs[k].Value.Content)
	}
	return nil
}
