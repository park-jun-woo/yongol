//ff:func feature=hurl type=parser control=sequence
//ff:what hexDigit — 16진 숫자 하나를 읽는다. 아니면 회복 가능한 실패
package hurl

// hexDigit reads one hexadecimal digit; otherwise it fails recoverably.
func hexDigit(r *reader) (int, *parseError) {
	pos := r.here()
	c, ok := r.read()
	if v := hexDigitValue(c); ok && v >= 0 {
		return v, nil
	}
	return 0, &parseError{pos: pos, recoverable: true, kind: errHexDigit}
}
