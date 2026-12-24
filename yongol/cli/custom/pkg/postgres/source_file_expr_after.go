//ff:func feature=postgres type=util control=sequence
//ff:what sourceFile.exprAfter — offset 이후 kind 토큰 다음부터 stop 전까지의 식 원문(DEFAULT 식 등)
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// exprAfter returns the source text of the expression that follows the
// first token of kind at or after offset (e.g. the expression after
// DEFAULT), ending before stopOffset or the element's end.
func (f *sourceFile) exprAfter(offset int, kind pg.Token, stopOffset int) string {
	k := f.findToken(f.tokenAt(offset), kind)
	if k >= len(f.tokens) {
		return ""
	}
	from := f.tokenAt(int(f.tokens[k].End))
	last, _ := f.scanSpan(from, stopOffset)
	return f.spanText(from, last)
}
