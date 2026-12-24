//ff:func feature=style type=parser control=sequence
//ff:what parser.layerRule — @layer components 블록을 읽는다(다른 층, 층 순서 문장은 CSP-003)
package style

import "github.com/tdewolff/parse/v2/css"

// layerRule reads `@layer components { ... }`. Other layers (base,
// utilities, theme) and the layer order statement are not in the subset.
func (p *parser) layerRule() {
	kw := p.peek()
	p.i++
	pre, end := p.prelude()
	names := significant(pre)
	switch {
	case end.tt != css.LeftBraceToken:
		p.report(kw.off, CodeStatement, "@layer without a block is not in the subset", "write @layer components { .name { @apply ...; } }")
	case len(names) != 1 || names[0].tt != css.IdentToken || names[0].text != "components":
		p.report(kw.off, CodeStatement, "@layer "+valueText(pre)+" is not in the subset", "only @layer components is read; base styles come from Tailwind preflight")
		p.skipBlock()
	default:
		p.block((*parser).componentItem)
	}
}
