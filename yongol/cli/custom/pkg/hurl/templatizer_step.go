//ff:func feature=hurl type=parser control=selection
//ff:what templatizer.step — 글자 하나로 상태를 옮긴다({ {{ } }} 인식)
package hurl

// step feeds one character to the state machine.
func (t *templatizer) step(ch encChar) *parseError {
	switch t.state {
	case stString:
		if ch.s == "{" {
			t.state = stFirstOpen
			return nil
		}
		t.add(ch.c, ch.s)
	case stFirstOpen:
		t.afterOpen(ch)
	case stTemplate:
		if t.exprStart == nil {
			p := ch.pos
			t.exprStart = &p
		}
		t.raw.WriteString(ch.s)
		if ch.s == "}" {
			t.state = stFirstClose
			return nil
		}
		t.add(ch.c, ch.s)
	case stFirstClose:
		return t.afterClose(ch)
	}
	return nil
}
