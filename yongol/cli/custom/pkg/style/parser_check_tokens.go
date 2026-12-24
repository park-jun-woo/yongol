//ff:func feature=style type=parser control=iteration dimension=1
//ff:what parser.checkTokens — 어휘 오류 토큰마다 CSP-002를 낸다
package style

// checkTokens reports every lexically broken token (CSP-002). The
// grammar still runs over them.
func (p *parser) checkTokens() {
	for _, t := range p.toks {
		if msg := badToken(t); msg != "" {
			p.report(t.off, CodeSyntax, msg, "")
		}
	}
}
