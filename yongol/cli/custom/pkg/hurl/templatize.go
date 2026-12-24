//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what templatize — 템플릿 글자들을 리터럴 조각과 자리표시자로 나눈다. 닫히지 않은 {{는 end에서 회복 불가
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// templatize splits chars into literal parts and placeholders, as
// templatize of hurl_core does. An unclosed "{{" fails non-recoverably at
// end with "expecting '}}'"; a lone "{" stays literal.
func templatize(r *reader, chars []encChar, end diagnostic.Pos) ([]TemplatePart, *parseError) {
	t := &templatizer{r: r}
	for _, ch := range chars {
		if err := t.step(ch); err != nil {
			return nil, err
		}
	}
	if t.state == stTemplate || t.state == stFirstClose {
		return nil, &parseError{pos: end, kind: errExpecting, arg: "}}"}
	}
	if t.state == stFirstOpen {
		t.add('{', "{")
	}
	t.flushText()
	return t.parts, nil
}
