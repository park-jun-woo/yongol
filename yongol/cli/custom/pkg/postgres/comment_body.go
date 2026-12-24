//ff:func feature=postgres type=util control=sequence
//ff:what commentBody — 주석 토큰에서 --, /* */ 표시를 떼어낸 본문과 그 오프셋
package postgres

import (
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// commentBody returns the text of a comment token without its "--" or
// "/*" ... "*/" markers, and the file offset where that text starts.
func commentBody(f *sourceFile, t *pg.ScanToken) (string, int) {
	text := f.text[t.Start:t.End]
	if t.Token == pg.Token_C_COMMENT {
		return strings.TrimSuffix(text[2:], "*/"), int(t.Start) + 2
	}
	return text[2:], int(t.Start) + 2
}
