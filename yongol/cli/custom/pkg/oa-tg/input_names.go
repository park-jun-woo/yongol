//ff:func feature=oatg type=util control=selection
//ff:what inputNames — op가 선언한 요청 입력 이름: 매개변수 전부와 본문 속성(객체가 아닌 본문은 body, JSON·폼이 아닌 본문은 뺀다)
package oatg

import (
	"maps"
	"slices"
)

// inputNames returns the request inputs o declares, the names the
// generated bridge fills into request: every parameter of the path item
// and of o (paramNames), then the properties of an object body (allOf
// parts included, allProps) or the single name body for a body whose type
// is not object. A body the bridge does not decode into fields (not
// application/json or form, bodySchema) adds none.
func inputNames(o operation) []string {
	names := paramNames(o, true)
	s := bodySchema(o.Op)
	switch {
	case s == nil:
		return names
	case s.Type != nil && !s.Type.Includes("object") && len(s.Properties) == 0:
		return append(names, "body")
	default:
		return append(names, slices.Sorted(maps.Keys(allProps(s)))...)
	}
}
