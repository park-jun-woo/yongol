//ff:func feature=postgres type=util control=sequence
//ff:what commentLine — 주석 토큰의 첫 줄(줄 끝 \r 제외)
package postgres

import (
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// commentLine returns the first line of a comment token, markers
// included: sqlc reads query metadata line by line.
func commentLine(f *sourceFile, t *pg.ScanToken) string {
	text := f.text[t.Start:t.End]
	if k := strings.IndexByte(text, '\n'); k >= 0 {
		text = text[:k]
	}
	return strings.TrimRight(text, "\r")
}
