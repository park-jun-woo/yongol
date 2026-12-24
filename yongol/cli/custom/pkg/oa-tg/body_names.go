//ff:func feature=oatg type=util control=selection
//ff:what bodyNames — request가 담는 본문 이름(객체 본문의 속성, 객체가 아닌 본문은 body)과 그 집합이 닫혔는지
package oatg

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// bodyNames returns the names the request root holds for op's body: the
// properties of an object body (allOf merged), or the single name body
// for a body whose type is not object. The second result is false when
// the names are not known in full: a body in another media type
// (multipart, binary) or an object whose property set is open
// (closedProps). An operation without a body holds none, closed.
func bodyNames(op *openapi3.Operation) ([]string, bool) {
	s := bodySchema(op)
	switch {
	case op.RequestBody == nil || op.RequestBody.Value == nil:
		return nil, true
	case s == nil:
		return nil, false
	case s.Type != nil && !s.Type.Includes("object") && len(s.Properties) == 0:
		return []string{"body"}, true
	}
	props, ok := closedProps(s)
	return slices.Sorted(maps.Keys(props)), ok
}
