//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what responseSchema — operation의 2xx 응답 본문 스키마(200, 201, 202, 나머지 2xx 순으로 본문 있는 첫 응답), 본문이 없으면 false
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// responseSchema returns the body schema of op's first 2xx response that
// has a body, trying 200, 201, 202 and then the other 2xx codes in order.
// It is false when no 2xx response has a body; a body without a schema
// gives a nil schema (unknown).
func responseSchema(op *openapi3.Operation) (*openapi3.Schema, bool) {
	resps := op.Responses.Map()
	for _, code := range successCodes(resps) {
		r := resps[code]
		if r == nil || r.Value == nil || len(r.Value.Content) == 0 {
			continue
		}
		return mediaSchema(r.Value.Content), true
	}
	return nil, false
}
