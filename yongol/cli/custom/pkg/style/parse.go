//ff:func feature=style type=parser control=sequence
//ff:what Parse — style.css 원문을 Sheet로 읽는다(부분집합 밖은 CSP-* 진단, 위치 순)
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Parse reads one style.css. Statements outside the Tailwind v4 subset are
// reported (CSP-*) and skipped; what is inside is kept in the Sheet.
// What the sheet may import is a check (CSV-001), not a parse rule.
// Diagnostics are sorted.
func Parse(path string, src []byte) (*Sheet, []diagnostic.Diagnostic) {
	sheet := &Sheet{File: path, src: src, lines: lineStarts(src)}
	p := &parser{sheet: sheet, toks: lex(src)}
	p.checkTokens()
	p.stylesheet()
	diagnostic.Sort(p.diags)
	return sheet, p.diags
}
