//ff:func feature=hurl type=parser control=sequence
//ff:what multilineChar — 여러 줄 글자 하나(escape 속성이면 이스케이프 해석; 틀린 이스케이프 뒤 글자는 Hurl처럼 건너뛰고 진단)
package hurl

// multilineChar reads one content character of a multiline string. With
// escape set it decodes an escape. Hurl 6.0.0 handles a bad escape ("\q")
// by keeping the character after it and losing "\q"; that is reproduced
// and the lost text reported.
func multilineChar(r *reader, escape bool) (encChar, bool) {
	start := r.idx
	pos := r.here()
	if !escape {
		c, _ := r.read()
		return encChar{c: c, s: string(c), pos: pos}, true
	}
	c, err := escapeChar(r)
	if err == nil {
		return encChar{c: c, s: r.readFrom(start), pos: pos}, true
	}
	if !err.recoverable {
		r.ignore(pos, "Hurl 6.0.0 drops "+quoteText(r.readFrom(start))+", not a valid escape in an escape multiline string")
	}
	pos = r.here()
	c, ok := r.read()
	return encChar{c: c, s: string(c), pos: pos}, ok
}
