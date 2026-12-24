//ff:func feature=hurl type=parser control=sequence
//ff:what jsonUnicode — \u 뒤 4자리(대리쌍이면 \uXXXX 하나 더, hurl처럼 | 로 합침). 틀린 쌍은 회복 불가
package hurl

// jsonUnicode reads the four hex digits after "\u", and a second "\uXXXX"
// when the first is a surrogate, and returns the code point. The pair is
// combined with "|" as hurl_core 6.0.0 does (so "\ud840\udc00" gives
// U+10000, not U+20000); the result is always a valid code point, so the
// invalid-character check of hurl_core cannot fail here and is left out.
func jsonUnicode(r *reader) (rune, *parseError) {
	cp, err := jsonHex4(r)
	if err != nil {
		return 0, err
	}
	if cp >= 0xd800 && cp < 0xe000 {
		if err := literal(r, "\\u"); err != nil {
			return 0, err
		}
		low := r.here()
		cp2, err := jsonHex4(r)
		if err != nil {
			return 0, err
		}
		if cp >= 0xdc00 || cp2 < 0xdc00 || cp2 >= 0xe000 {
			return 0, &parseError{pos: low, kind: errUnicode}
		}
		cp = ((cp - 0xd800) << 10) | (cp2 - 0xdc00 + 0x10000)
	}
	return rune(cp), nil
}
