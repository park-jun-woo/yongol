//ff:func feature=style type=parser control=iteration dimension=1
//ff:what parser.skipBlock — 현재 { 부터 짝이 맞는 } 까지 건너뛴다(끝까지 안 닫히면 CSP-002)
package style

// skipBlock skips the block opened by the current "{" through its matching
// "}". A block still open at the end is reported at its "{".
func (p *parser) skipBlock() {
	open := p.peek()
	depth := 0
	for ; p.i < len(p.toks); p.i++ {
		depth += braceDelta(p.toks[p.i].tt)
		if depth == 0 {
			p.i++
			return
		}
	}
	p.report(open.off, CodeSyntax, "block is not closed by }", "")
}
