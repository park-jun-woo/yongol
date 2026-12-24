//ff:func feature=style type=parser control=selection
//ff:what parser.peek — 현재 토큰(끝이면 원문 길이 자리의 ErrorToken)
package style

import "github.com/tdewolff/parse/v2/css"

// peek returns the current token, or an ErrorToken at the end of the
// source once every token is consumed.
func (p *parser) peek() tok {
	switch {
	case p.i < len(p.toks):
		return p.toks[p.i]
	default:
		return tok{tt: css.ErrorToken, off: len(p.sheet.src)}
	}
}
