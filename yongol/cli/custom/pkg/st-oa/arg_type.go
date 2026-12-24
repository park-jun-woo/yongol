//ff:func feature=stoa type=util control=selection
//ff:what argType — op 인자 하나가 받는 형과 그것이 경로·쿼리 매개변수인지(본문 필드면 아님). 모르면 nil
package stoa

// argType is the type the argument name of o takes: a path or query
// parameter's schema (param true), or the request body field's schema of
// an action. nil when it is not known.
func argType(u use, o operation, name string) (*vtype, bool) {
	if p := paramOf(o, name); p != nil {
		return typeOf(paramSchema(p)), true
	}
	return typeOf(fieldSchema(bodyOf(u, o), name)), false
}
