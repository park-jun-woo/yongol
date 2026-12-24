//ff:func feature=style type=parser control=selection
//ff:what parser.atRule — 최상위 at-rule을 이름으로 나눈다(@import, @theme, @layer, @custom-variant 밖은 진단)
package style

import "strings"

// atRule dispatches a top-level at-rule by name (case-insensitive).
func (p *parser) atRule() {
	t := p.peek()
	switch name := strings.ToLower(t.text); name {
	case "@import":
		p.importRule()
	case "@theme":
		p.themeRule()
	case "@layer":
		p.layerRule()
	case "@custom-variant":
		p.variantRule()
	default:
		p.report(t.off, CodeStatement, name+" is not in the subset", atRuleAdvice(name))
		p.skipStatement()
	}
}
