//ff:func feature=style type=parser control=sequence
//ff:what parser.applyRule — `@apply 유틸리티...;` 를 읽어 현재 컴포넌트에 담는다(블록이면 CSP-007, 비면 CSP-010)
package style

import "github.com/tdewolff/parse/v2/css"

// applyRule reads `@apply <utilities>;` into the current component.
func (p *parser) applyRule() {
	kw := p.peek()
	p.i++
	pre, end := p.prelude()
	if end.tt == css.LeftBraceToken {
		p.report(kw.off, CodeComponent, "@apply has a block", "write @apply <utilities>;")
		p.skipBlock()
		return
	}
	p.comp.Apply = p.sheet.pos(kw.off)
	p.comp.applyOff, p.comp.applyEnd = kw.off, end.off+boolInt(end.tt == css.SemicolonToken)
	p.comp.Utilities = splitUtilities(p.sheet, pre)
	if len(p.comp.Utilities) == 0 {
		p.report(kw.off, CodeEmptyApply, "@apply has no utility", "")
	}
}
