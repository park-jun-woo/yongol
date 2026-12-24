//ff:func feature=style type=parser control=iteration dimension=1
//ff:what parser.prelude — 깊이 0의 ; { } 또는 끝까지 토큰을 모은다(; 는 먹고 { } 는 남긴다)
package style

import "github.com/tdewolff/parse/v2/css"

// prelude collects tokens from the current one up to the first ";", "{"
// or "}" outside parentheses and brackets, or the end. It consumes a ";"
// and returns the stopping token; "{", "}" and the end are left in place.
func (p *parser) prelude() ([]tok, tok) {
	var toks []tok
	depth := 0
	for {
		t := p.peek()
		if t.tt == css.ErrorToken || depth == 0 && endsPrelude(t.tt) {
			p.i += boolInt(t.tt == css.SemicolonToken)
			return toks, t
		}
		depth = max(depth+bracketDelta(t), 0)
		toks = append(toks, t)
		p.i++
	}
}
