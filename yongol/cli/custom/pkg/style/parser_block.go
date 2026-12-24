//ff:func feature=style type=parser control=iteration dimension=1
//ff:what parser.block — 현재 { 블록 안의 문장을 item으로 하나씩 읽고 } 를 먹는다(안 닫히면 CSP-002)
package style

import "github.com/tdewolff/parse/v2/css"

// block reads the block opened by the current "{": item is called on every
// statement start (never on whitespace, "}" or the end) and must consume
// at least one token. A block still open at the end is reported at its "{".
func (p *parser) block(item func(*parser)) {
	open := p.peek()
	p.i++
	for {
		p.skipSpace()
		switch t := p.peek(); t.tt {
		case css.ErrorToken:
			p.report(open.off, CodeSyntax, "block is not closed by }", "")
			return
		case css.RightBraceToken:
			p.i++
			return
		default:
			item(p)
		}
	}
}
