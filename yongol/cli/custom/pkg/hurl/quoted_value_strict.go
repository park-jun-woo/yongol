//ff:func feature=hurl type=parser control=sequence
//ff:what quotedValueStrict — "..." 템플릿, 실패는 회복 불가(jsonpath·header 등 인자)
package hurl

// quotedValueStrict reads a quoted template; any failure is
// non-recoverable.
func quotedValueStrict(r *reader) (Value, *parseError) {
	return nonRecoverable(r, quotedValue)
}
