//ff:func feature=style type=parser control=sequence
//ff:what parser.themeRule — @theme 블록을 읽는다(옵션 inline·static 등과 블록 없는 꼴은 CSP-005)
package style

import "github.com/tdewolff/parse/v2/css"

// themeRule reads an @theme block. Options (inline, static, default,
// reference) are not in the subset: values are literal, so inline has
// nothing to inline, and every token is meant to be used.
func (p *parser) themeRule() {
	kw := p.peek()
	p.i++
	pre, end := p.prelude()
	if end.tt != css.LeftBraceToken {
		p.report(kw.off, CodeTheme, "@theme has no block", "write @theme { --name: value; }")
		return
	}
	if opts := significant(pre); len(opts) > 0 {
		p.report(opts[0].off, CodeTheme, "@theme option "+opts[0].text+" is not in the subset", "write a plain @theme block with literal values")
	}
	p.block((*parser).themeItem)
}
