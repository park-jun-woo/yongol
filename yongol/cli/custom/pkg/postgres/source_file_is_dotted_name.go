//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what sourceFile.isDottedName — 토큰 first..last가 공백 없는 이름(a 또는 a.b …)인지
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// isDottedName reports whether tokens first..last spell `a` or `a.b...`
// with no space between them, every part an unquoted word.
func (f *sourceFile) isDottedName(first, last int) bool {
	for i := first; i <= last; i++ {
		t := f.tokens[i]
		wantWord := (i-first)%2 == 0
		if (i > first && t.Start != f.tokens[i-1].End) || wantWord != (isWord(t) && isIdentStart(f.text[t.Start])) {
			return false
		}
		if !wantWord && t.Token != pg.Token_ASCII_46 {
			return false
		}
	}
	return (last-first)%2 == 0
}
