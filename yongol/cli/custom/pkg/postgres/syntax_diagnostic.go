//ff:func feature=postgres type=parser control=sequence
//ff:what syntaxDiagnostic — pg_query 오류를 주어진 코드의 위치 있는 문법 진단으로(커서는 읽힌 본문의 문자 단위 → 바이트, 원문은 메시지, 나머지 오류 필드는 근거)
package postgres

import (
	"errors"
	"fmt"

	"github.com/pganalyze/pg_query_go/v6/parser"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// syntaxDiagnostic converts a pg_query scan/parse error of parsed, the
// text pg_query read: f.text itself, or for queries f.text with the sqlc
// references overwritten (same bytes, possibly fewer characters). Its
// Cursorpos is a 1-based character position in parsed (0 = unknown),
// converted to a byte offset there, which is the same byte offset in
// f.text. The message is err.Error() verbatim; the other fields of a
// parser.Error (Context, and the libpg_query function, file and line that
// raised it) go to Basis so nothing pg_query reports is dropped. code is
// schema.CodeSyntax for DDL, schema.CodeQuerySyntax for queries.
func syntaxDiagnostic(f *sourceFile, parsed, code string, err error) diagnostic.Diagnostic {
	offset := 0
	var basis []string
	var pe *parser.Error
	if errors.As(err, &pe) {
		if pe.Cursorpos > 0 {
			offset = runeOffsetToByte(parsed, pe.Cursorpos-1)
		}
		if pe.Context != "" {
			basis = append(basis, "pg_query context: "+pe.Context)
		}
		basis = append(basis, fmt.Sprintf("pg_query raised it in %s (%s:%d)", pe.Funcname, pe.Filename, pe.Lineno))
	}
	d := newDiagnostic(f.pos(offset), code, err.Error())
	d.Basis = basis
	return d
}
