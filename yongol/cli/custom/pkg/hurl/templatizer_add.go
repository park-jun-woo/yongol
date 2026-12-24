//ff:func feature=hurl type=parser control=sequence
//ff:what templatizer.add — 해석한 글자와 원문을 현재 조각에 붙인다
package hurl

// add appends a decoded rune and its source text to the current run.
func (t *templatizer) add(c rune, s string) {
	t.value.WriteRune(c)
	t.encoded.WriteString(s)
}
