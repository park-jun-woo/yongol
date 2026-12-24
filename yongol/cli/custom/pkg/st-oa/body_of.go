//ff:func feature=stoa type=util control=sequence
//ff:what bodyOf — action의 요청 본문 스키마. 본문·operation이 없거나 action이 아니면 nil
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// bodyOf is the request body schema of an action's operation; nil for a
// fetch, an operation without a body or an unresolved schema.
func bodyOf(u use, o operation) *openapi3.Schema {
	if u.Attr != "data-action" || o.Op == nil {
		return nil
	}
	s, _ := requestSchema(o.Op)
	return s
}
