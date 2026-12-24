//ff:type feature=postgres type=model
//ff:what sourceFile — 파일 하나의 본문·줄 시작 위치·pg_query 토큰·진단을 담는 변환 문맥
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// sourceFile is the conversion context of one file: its text, the byte
// offset where each line starts, the pg_query scan tokens (comments
// included) and the diagnostics reported so far.
type sourceFile struct {
	path       string
	text       string
	lineStarts []int
	tokens     []*pg.ScanToken
	diags      []diagnostic.Diagnostic
}
