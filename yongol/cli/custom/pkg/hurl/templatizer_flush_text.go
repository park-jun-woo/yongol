//ff:func feature=hurl type=parser control=sequence
//ff:what templatizer.flushText — 모인 리터럴 글을 조각으로 내보내고 비운다
package hurl

// flushText emits the collected literal text, if any, as a part.
func (t *templatizer) flushText() {
	if t.value.Len() > 0 {
		t.parts = append(t.parts, TemplatePart{Text: t.value.String()})
	}
	t.value.Reset()
	t.encoded.Reset()
}
