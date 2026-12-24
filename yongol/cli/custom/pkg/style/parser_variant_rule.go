//ff:func feature=style type=parser control=sequence
//ff:what parser.variantRule — `@custom-variant dark (<선택자>);` 를 읽는다(다른 이름·블록 꼴·비공식 선택자·두 번째 선언은 CSP-008)
package style

import (
	"strings"

	"github.com/tdewolff/parse/v2/css"
)

// variantRule reads `@custom-variant dark (<selector>);`. The selector
// must be one of the two forms of the Tailwind v4 dark mode documentation,
// so the generator knows how the page switches to dark.
func (p *parser) variantRule() {
	kw := p.peek()
	p.i++
	pre, end := p.prelude()
	sig := significant(pre)
	if end.tt == css.LeftBraceToken {
		p.report(kw.off, CodeVariant, "@custom-variant block form is not in the subset", darkAdvice)
		p.skipBlock()
		return
	}
	if len(sig) == 0 || sig[0].tt != css.IdentToken || sig[0].text != "dark" {
		p.report(kw.off, CodeVariant, "only @custom-variant dark is in the subset", "other states are the built-in variants (hover:, focus:, disabled:, md:)")
		return
	}
	sel := strings.TrimSpace(valueText(pre[indexOf(pre, sig[0])+1:]))
	strategy := darkStrategy(sel)
	switch {
	case end.tt != css.SemicolonToken:
		p.report(kw.off, CodeSyntax, "@custom-variant is not closed by ;", "")
	case strategy == "":
		p.report(kw.off, CodeVariant, "dark selector "+quoteOr(sel)+" is not an official form", darkAdvice)
	case p.sheet.Dark != nil:
		p.report(kw.off, CodeVariant, "@custom-variant dark is declared twice", "")
	default:
		inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(sel, "("), ")"))
		p.sheet.Dark = &Variant{Name: "dark", Selector: inner, Strategy: strategy, Pos: p.sheet.pos(kw.off)}
	}
}
