//ff:func feature=style type=parser control=sequence
//ff:what parser.importRule — `@import "<경로>";` 하나를 읽는다(그 밖의 꼴은 CSP-004)
package style

import "github.com/tdewolff/parse/v2/css"

// importRule reads `@import "<path>";`. url(), media queries and the
// layer(), prefix(), source() and theme() options are not in the subset.
func (p *parser) importRule() {
	kw := p.peek()
	p.i++
	pre, end := p.prelude()
	args := significant(pre)
	switch {
	case end.tt == css.LeftBraceToken:
		p.report(kw.off, CodeImport, "@import has a block", `write @import "<path>";`)
		p.skipBlock()
	case len(args) != 1 || args[0].tt != css.StringToken:
		p.report(kw.off, CodeImport, "@import takes one quoted path and no options", `write @import "tailwindcss";`)
	case end.tt != css.SemicolonToken:
		p.report(kw.off, CodeSyntax, "@import is not closed by ;", "")
	default:
		p.sheet.Imports = append(p.sheet.Imports, Import{Path: unquote(args[0].text), Pos: p.sheet.pos(kw.off)})
	}
}
