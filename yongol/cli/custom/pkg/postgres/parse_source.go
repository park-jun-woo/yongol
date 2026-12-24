//ff:func feature=postgres type=parser control=sequence
//ff:what parseSource — 파일 하나를 pg_query로 Scan·Parse 하고 문장을 조각으로 바꿔 주석 표시를 붙인다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseSource converts one file: pg_query Scan gives the tokens
// (comments included) and Parse the statements; neither result is
// re-read as text. A scan or parse error makes the whole file one
// syntax diagnostic.
func parseSource(s source) ([]fragment, []diagnostic.Diagnostic) {
	f := newSourceFile(s.path, string(s.src))
	scan, err := pg.Scan(f.text)
	if err != nil {
		return nil, []diagnostic.Diagnostic{syntaxDiagnostic(f, f.text, schema.CodeSyntax, err)}
	}
	tree, err := pg.Parse(f.text)
	if err != nil {
		return nil, []diagnostic.Diagnostic{syntaxDiagnostic(f, f.text, schema.CodeSyntax, err)}
	}
	f.tokens = scan.Tokens
	frags := convertStmts(f, tree.Stmts)
	attachAnnotations(f, frags)
	return frags, f.diags
}
