//ff:func feature=style type=parser control=selection
//ff:what parser.statement — 최상위 문장 하나: at-rule은 나눠 읽고, 그 밖(규칙, 짝 없는 닫는 괄호)은 진단 후 건너뛴다
package style

import "github.com/tdewolff/parse/v2/css"

// statement reads one top-level statement. Only at-rules may stand at the
// top level; a plain rule (selector { ... }) is not in the subset.
func (p *parser) statement() {
	t := p.peek()
	switch t.tt {
	case css.AtKeywordToken:
		p.atRule()
	case css.RightBraceToken, css.RightParenthesisToken, css.RightBracketToken:
		p.report(t.off, CodeSyntax, "unmatched "+t.text, "")
		p.i++
	default:
		p.report(t.off, CodeStatement, "top-level rule is not in the subset", "declare tokens in @theme and component classes in @layer components; plain CSS rules are not read")
		p.skipStatement()
	}
}
