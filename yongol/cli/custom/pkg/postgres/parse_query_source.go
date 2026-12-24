//ff:func feature=postgres type=parser control=sequence
//ff:what parseQuerySource — 쿼리 파일 하나를 Scan으로 sqlc 표기를 찾아 $1로 덮은 뒤 Parse 하고 문장마다 쿼리로 바꾼다(출처 feature 폴더 이름을 붙인다)
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseQuerySource converts one query file. pg_query Scan gives the
// tokens (comments included), from which the sqlc references are found;
// they are overwritten in place with "$1" (or `t.*` for sqlc.embed), so
// every byte offset is unchanged, and the result is Parsed. A scan or
// parse error makes the whole file one syntax diagnostic. Every query
// carries the source's feature folder name.
func parseQuerySource(s source) ([]schema.Query, []diagnostic.Diagnostic) {
	f := newSourceFile(s.path, string(s.src))
	scan, err := pg.Scan(f.text)
	if err != nil {
		return nil, []diagnostic.Diagnostic{syntaxDiagnostic(f, f.text, schema.CodeQuerySyntax, err)}
	}
	f.tokens = scan.Tokens
	qf := &queryFile{sourceFile: f, embeds: map[int]bool{}, headers: map[int]bool{}}
	qf.refs = findSQLCRefs(qf)
	parsed := rewriteRefs(f.text, qf.refs)
	tree, err := pg.Parse(parsed)
	if err != nil {
		return nil, append(f.diags, syntaxDiagnostic(f, parsed, schema.CodeQuerySyntax, err))
	}
	queries := withFeature(convertQueries(qf, tree.Stmts), s.feature)
	reportOrphanNames(qf)
	reportUnusedEmbeds(qf)
	return queries, f.diags
}
