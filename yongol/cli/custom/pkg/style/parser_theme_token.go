//ff:func feature=style type=parser control=sequence
//ff:what parser.themeToken — `--이름: 값;` 하나를 Token으로 읽는다(이름 끝 * 는 네임스페이스 초기화)
package style

import "github.com/tdewolff/parse/v2/css"

// themeToken reads one `--name: value;`. A "*" right after the name makes
// the namespace reset form (--color-*: initial). The last declaration of a
// block may omit its ";".
func (p *parser) themeToken() {
	name := p.peek()
	full := name.text
	p.i++
	if t := p.peek(); t.tt == css.DelimToken && t.text == "*" {
		full += "*"
		p.i++
	}
	p.skipSpace()
	if p.peek().tt != css.ColonToken {
		p.report(name.off, CodeTheme, full+" has no ':'", "write "+full+": value;")
		p.skipStatement()
		return
	}
	p.i++
	vals, end := p.prelude()
	if end.tt == css.LeftBraceToken {
		p.report(name.off, CodeTheme, full+" has a block value", "theme token values are plain values")
		p.skipBlock()
		return
	}
	sig := significant(vals)
	if len(sig) == 0 {
		p.report(name.off, CodeTheme, full+" has no value", "")
		return
	}
	ns, key, sub, reset := classify(full)
	p.sheet.Tokens = append(p.sheet.Tokens, Token{Name: full, Namespace: ns, Key: key, Sub: sub, Reset: reset, Value: valueText(vals), Pos: p.sheet.pos(name.off), ValuePos: p.sheet.pos(sig[0].off)})
}
