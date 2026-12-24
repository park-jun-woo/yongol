//ff:func feature=hurl type=parser control=sequence
//ff:what jsonTrailingComma — 첫 원소 뒤부터 ","를 읽고, 공백 뒤가 닫는 괄호면 회복 불가 "trailing comma"
package hurl

// jsonTrailingComma reads the "," between two elements (nothing before the
// first one, count 0); when the next non-whitespace character is the
// closing bracket it fails non-recoverably at the comma.
func jsonTrailingComma(r *reader, closing rune, count int) *parseError {
	if count == 0 {
		return nil
	}
	pos := r.here()
	if err := literal(r, ","); err != nil {
		return err
	}
	if c, ok := r.peekIf(func(c rune) bool { return !isJSONWhitespace(c) }); ok && c == closing {
		return &parseError{pos: pos, kind: errJSONTrailingComma}
	}
	return nil
}
