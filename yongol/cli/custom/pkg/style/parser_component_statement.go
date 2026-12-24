//ff:func feature=style type=parser control=selection
//ff:what parser.componentStatement — 컴포넌트 본문 문장 하나: @apply 하나만 읽고 그 밖(속성, 중첩, 둘째 @apply)은 CSP-007
package style

import (
	"strings"

	"github.com/tdewolff/parse/v2/css"
)

// componentStatement reads one statement of a component body. The body is
// exactly one @apply: CSS properties, nested rules and other at-rules are
// not in the subset.
func (p *parser) componentStatement() {
	t := p.peek()
	switch {
	case t.tt == css.SemicolonToken:
		p.i++
	case t.tt == css.AtKeywordToken && strings.ToLower(t.text) == "@apply" && p.comp.applyEnd == 0:
		p.applyRule()
	case t.tt == css.AtKeywordToken && strings.ToLower(t.text) == "@apply":
		p.report(t.off, CodeComponent, "second @apply in component ."+p.comp.Name, "put every utility in one @apply")
		p.skipStatement()
	default:
		p.report(t.off, CodeComponent, "component ."+p.comp.Name+" has a statement other than @apply", "a component body is one @apply of utilities; CSS properties and nested rules are not in the subset")
		p.skipStatement()
	}
}
