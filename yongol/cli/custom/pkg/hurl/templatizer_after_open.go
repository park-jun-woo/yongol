//ff:func feature=hurl type=parser control=sequence
//ff:what templatizer.afterOpen — "{" 다음 글자: "{"면 자리표시자 시작, 아니면 "{"를 글로 되돌린다
package hurl

// afterOpen handles the character after a "{": a second "{" opens a
// placeholder, anything else makes the "{" literal.
func (t *templatizer) afterOpen(ch encChar) {
	if ch.s == "{" {
		t.flushText()
		t.state = stTemplate
		return
	}
	t.add('{', "{")
	t.add(ch.c, ch.s)
	t.state = stString
}
