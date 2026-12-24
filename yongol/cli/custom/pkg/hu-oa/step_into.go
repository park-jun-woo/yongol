//ff:func feature=huoa type=util control=selection
//ff:what stepInto — 스키마에서 jsonpath 단계 하나를 걷는다: 다음 스키마, 닿을 수 없으면 거짓, 판정할 수 없으면 멈춤
package huoa

import "github.com/getkin/kin-openapi/openapi3"

// stepInto takes step st into s. It returns the schema the step reaches;
// ok false when the step cannot reach anything in s (a name on an array
// or a scalar or missing from a closed object, an index on a closed
// object or a scalar); stop true when s cannot judge the rest (an open
// object, an untyped schema, an array without items).
func stepInto(s *openapi3.Schema, st pathStep) (next *openapi3.Schema, ok, stop bool) {
	props, closed := closedProps(s)
	switch {
	case s.Type.Includes("array") && st.Index:
		if s.Items == nil || s.Items.Value == nil {
			return nil, true, true
		}
		return s.Items.Value, true, false
	case s.Type.Includes("array") || isScalar(s) || (st.Index && closed):
		return nil, false, false
	case !closed || st.Index:
		return nil, true, true
	case props[st.Name] == nil:
		return nil, false, false
	default:
		return props[st.Name].Value, true, props[st.Name].Value == nil
	}
}
