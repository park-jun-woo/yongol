//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what delimitedChars — 닫는 구분자 앞까지 템플릿 글자들을 모은다(회복 가능한 실패에서 멈춤)
package hurl

// delimitedChars collects template characters until anyChar fails
// recoverably (the closing delimiter, a control character or the end of the
// text), leaving the cursor on that character.
func delimitedChars(r *reader, except string) ([]encChar, *parseError) {
	var chars []encChar
	for {
		start := r.idx
		pos := r.here()
		c, s, err := anyChar(r, except)
		if err != nil && err.recoverable {
			r.idx = start
			return chars, nil
		}
		if err != nil {
			return nil, err
		}
		chars = append(chars, encChar{c: c, s: s, pos: pos})
	}
}
