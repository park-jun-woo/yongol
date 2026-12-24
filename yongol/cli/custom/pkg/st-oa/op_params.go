//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what opParams — operation에 적용되는 파라미터(경로 항목 것 + operation 것, 같은 이름·위치는 operation 것이 이긴다)
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// opParams returns the parameters that apply to o: the path item's, then
// the operation's, the operation's overriding a path item parameter with
// the same name and location. Unresolved parameters are left out.
func opParams(o operation) []*openapi3.Parameter {
	var refs openapi3.Parameters
	if o.Item != nil {
		refs = append(refs, o.Item.Parameters...)
	}
	refs = append(refs, o.Op.Parameters...)
	var out []*openapi3.Parameter
	for i, ref := range refs {
		if ref.Value != nil && !overridden(refs[i+1:], ref.Value) {
			out = append(out, ref.Value)
		}
	}
	return out
}
