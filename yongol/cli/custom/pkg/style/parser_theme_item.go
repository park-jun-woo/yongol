//ff:func feature=style type=parser control=selection
//ff:what parser.themeItem — @theme 안 문장 하나: 사용자 정의 속성만 읽고 그 밖(일반 속성, @keyframes, 규칙)은 CSP-005
package style

import "github.com/tdewolff/parse/v2/css"

// themeItem reads one statement of an @theme block. Only custom property
// declarations are theme tokens.
func (p *parser) themeItem() {
	t := p.peek()
	switch t.tt {
	case css.CustomPropertyNameToken:
		p.themeToken()
	case css.SemicolonToken:
		p.i++
	case css.AtKeywordToken:
		p.report(t.off, CodeTheme, t.text+" in @theme is not in the subset", "@theme holds only --name: value; declarations")
		p.skipStatement()
	default:
		p.report(t.off, CodeTheme, "only --name: value; declarations are theme tokens", "a plain CSS property or rule in @theme is not read")
		p.skipStatement()
	}
}
