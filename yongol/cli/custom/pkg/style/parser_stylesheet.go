//ff:func feature=style type=parser control=iteration dimension=1
//ff:what parser.stylesheet — 최상위 문장을 끝까지 하나씩 읽는다
package style

import "github.com/tdewolff/parse/v2/css"

// stylesheet reads top-level statements until the end of the source.
func (p *parser) stylesheet() {
	for {
		p.skipSpace()
		if p.peek().tt == css.ErrorToken {
			return
		}
		p.statement()
	}
}
