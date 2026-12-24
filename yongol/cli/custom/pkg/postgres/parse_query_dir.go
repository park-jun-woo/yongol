//ff:func feature=postgres type=parser control=sequence
//ff:what ParseQueryDir — Models 폴더(models/<featureId>/*.sql)를 쿼리 목록과 진단으로 바꾼다. 배치 위반은 진단
package postgres

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseQueryDir parses the Models folder dir (specs/dbs/<db>/models). Its
// layout is fixed: every query file is dir/<featureId>/<file>.sql, one
// feature folder level, nothing deeper. A .sql file directly in dir (MOP-010), a
// folder inside a feature folder (MOP-011) and a file that is neither .sql
// nor .md (MOP-012) are reported and not read; hidden entries and .md
// notes are ignored. Each query carries its feature folder name in
// Query.Feature. Queries keep path order (feature folder, file name, then
// position in the file); a name used twice anywhere in dir keeps the first
// query (MOV-001). Diagnostics are sorted by position.
func ParseQueryDir(dir string) ([]schema.Query, []diagnostic.Diagnostic) {
	srcs, diags := readModelsDir(dir)
	queries, more := parseQuerySources(srcs)
	return queries, sortDiagnostics(append(diags, more...))
}
