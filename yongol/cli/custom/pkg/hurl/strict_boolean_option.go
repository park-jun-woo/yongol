//ff:func feature=hurl type=parser control=sequence
//ff:what strictBooleanOption — booleanOption, 실패는 회복 불가
package hurl

// strictBooleanOption reads a boolean option value; any failure is
// non-recoverable.
func strictBooleanOption(r *reader) (Value, *parseError) {
	return nonRecoverable(r, booleanOption)
}
