//ff:func feature=stoa type=util control=sequence
//ff:what bareEvent — 맨 참조 data-in(action)이 읽는 이벤트 값의 스키마(같은 페이지의 쓰는 컴포넌트 계약에서). 맨 참조가 아니거나 모르면 nil
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// bareEvent is the schema of the value a bare data-in of u sends: the
// payload of the event that writes the key, from the contract of the
// component writing it. nil for the object form or when it is not known.
func bareEvent(in *input, u use) *openapi3.Schema {
	if u.El.In == nil || u.El.In.Whole == nil {
		return nil
	}
	return keySchema(in, u.Scope, u.El.In.Whole.Path[0])
}
