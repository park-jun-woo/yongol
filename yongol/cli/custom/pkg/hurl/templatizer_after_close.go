//ff:func feature=hurl type=parser control=sequence
//ff:what templatizer.afterClose — "}" 다음 글자: "}"면 식을 읽어 자리표시자로, 아니면 "}"와 함께 식에 붙인다
package hurl

import (
	"strings"
)

// afterClose handles the character after a "}" inside a placeholder. A
// second "}" closes it: the collected source is parsed as an expression
// (surrounding spaces allowed). Hurl 6.0.0 ignores whatever follows the
// expression ("{{a b}}" is "{{a}}"); that text is reported, not dropped.
// Any other character keeps "}" and itself in the expression (and, as in
// hurl_core, every later character gets a "}" before it in the expression
// source until "}" comes).
func (t *templatizer) afterClose(ch encChar) *parseError {
	if ch.s != "}" {
		t.add('}', "}")
		t.add(ch.c, ch.s)
		t.raw.WriteString(ch.s)
		return nil
	}
	sub := newReader(t.encoded.String(), *t.exprStart, t.r.ignored)
	zeroOrMoreSpaces(sub)
	p, err := expr(sub)
	if err != nil {
		return err
	}
	zeroOrMoreSpaces(sub)
	if !sub.isEOF() {
		raw := strings.TrimSuffix(t.raw.String(), "}")
		sub.ignore(*t.exprStart, "Hurl 6.0.0 reads "+quoteText("{{"+raw+"}}")+" as {{"+p.Name+"}} and ignores the rest")
	}
	t.parts = append(t.parts, TemplatePart{Placeholder: &p})
	t.value.Reset()
	t.encoded.Reset()
	t.raw.Reset()
	t.exprStart = nil
	t.state = stString
	return nil
}
