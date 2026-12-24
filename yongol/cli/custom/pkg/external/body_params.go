//ff:func feature=external type=generator control=sequence
//ff:what bodyParams — 요청 본문의 입력: JSON 객체면 최상위 속성마다 하나, 아니면 body 하나. JSON 아닌 필수 본문은 오류
package external

import (
	"errors"

	"github.com/getkin/kin-openapi/openapi3"
)

// bodyParams makes the inputs of the request body of op. A JSON object
// body with properties gives one input per property (fieldParams); when
// that fails (a name gives no input name, or two names meet, among
// themselves or with params) or the body is no such object, it is one
// input body holding the whole JSON body. A body that is not JSON is left
// out when optional and an error when required.
func bodyParams(op *openapi3.Operation, params []param) ([]param, error) {
	if op.RequestBody == nil || op.RequestBody.Value == nil {
		return nil, nil
	}
	rb := op.RequestBody.Value
	media := jsonMedia(rb.Content)
	if media == nil {
		if rb.Required {
			return nil, errors.New("required request body is not JSON")
		}
		return nil, nil
	}
	if fields, ok := fieldParams(media.Schema, rb.Required, params); ok {
		return fields, nil
	}
	kind := schemaKind(media.Schema)
	return []param{{Input: "body", In: "json", Key: "body", Kind: kind, Type: usageType(kind), Required: rb.Required}}, nil
}
