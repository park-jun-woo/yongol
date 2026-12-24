//ff:func feature=style type=parser control=sequence
//ff:what parser.skipStatement — 문장 하나를 건너뛴다(머리, 그리고 블록이 있으면 블록까지)
package style

import "github.com/tdewolff/parse/v2/css"

// skipStatement skips the statement at the current token: its prelude and,
// when one follows, its block. It always consumes at least one token when
// the current token is not "}" or the end.
func (p *parser) skipStatement() {
	if _, end := p.prelude(); end.tt == css.LeftBraceToken {
		p.skipBlock()
	}
}
