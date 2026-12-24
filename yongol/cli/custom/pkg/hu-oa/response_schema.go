//ff:func feature=huoa type=util control=sequence
//ff:what responseSchema — 요청이 기대한 상태에 operation이 선언한 응답의 application/json 스키마(없거나 HTTP *이면 nil)
package huoa

import "github.com/getkin/kin-openapi/openapi3"

// responseSchema returns the application/json schema of the response
// c.Op declares for the status c expects (responseFor), nil when c has
// no response line, expects HTTP *, the status is not declared or the
// response has no JSON schema.
func responseSchema(c call) *openapi3.Schema {
	r := c.Entry.Response
	if r == nil || r.StatusAny {
		return nil
	}
	ref := responseFor(c.Op.Op, r.Status)
	if ref == nil || ref.Value == nil {
		return nil
	}
	return jsonSchema(ref.Value.Content)
}
