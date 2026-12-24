//ff:func feature=style type=parser control=sequence
//ff:what parser.componentItem — @layer components 안 문장 하나를 컴포넌트 규칙으로 읽는다(선택자는 클래스 하나)
package style

import "github.com/tdewolff/parse/v2/css"

// componentItem reads one statement of @layer components: a rule whose
// selector is exactly one class, with a body of one @apply.
func (p *parser) componentItem() {
	t := p.peek()
	if t.tt == css.SemicolonToken {
		p.i++
		return
	}
	pre, end := p.prelude()
	if end.tt != css.LeftBraceToken {
		p.report(t.off, CodeComponent, "statement in @layer components is not a component rule", "write .name { @apply ...; }")
		return
	}
	name, ok := className(pre)
	if !ok {
		p.report(t.off, CodeSelector, "component selector "+quoteOr(valueText(pre))+" is not one class", "write one class selector (.name); states and nesting are variants in @apply (hover:, dark:)")
		p.skipBlock()
		return
	}
	c := Component{Name: name, Pos: p.sheet.pos(t.off)}
	p.comp = &c
	p.block((*parser).componentStatement)
	if c.applyEnd == 0 {
		p.report(t.off, CodeComponent, "component ."+name+" has no @apply", "write .name { @apply <utilities>; }")
	}
	p.sheet.Components = append(p.sheet.Components, c)
}
