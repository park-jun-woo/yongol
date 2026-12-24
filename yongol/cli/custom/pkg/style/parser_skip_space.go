//ff:func feature=style type=parser control=iteration dimension=1
//ff:what parser.skipSpace — 공백·주석 토큰을 건너뛴다
package style

// skipSpace moves past whitespace and comments.
func (p *parser) skipSpace() {
	for p.i < len(p.toks) && isSpace(p.toks[p.i]) {
		p.i++
	}
}
