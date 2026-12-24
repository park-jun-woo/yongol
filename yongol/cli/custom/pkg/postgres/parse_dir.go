//ff:func feature=postgres type=parser control=sequence
//ff:what ParseDir — 데이터베이스 하나의 DDL 디렉터리(*.sql)를 테이블 목록과 진단으로 바꾼다(@data_migration 파일이 있는지도 본다)
package postgres

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseDir parses the PostgreSQL DDL of one database: every *.sql file
// directly inside dir (not subdirectories, not hidden files), in file name
// order. Statements about the same table are merged across files.
// Tables are sorted by (Schema, Name); diagnostics by position. The
// @data_migration file of a table must exist, relative to dir.
func ParseDir(dir string) ([]schema.Table, []diagnostic.Diagnostic) {
	srcs, diags := readSQLDir(dir, schema.CodeRead)
	tables, more := parseSources(srcs)
	diags = append(diags, more...)
	diags = append(diags, checkDataMigrations(dir, tables)...)
	return tables, sortDiagnostics(diags)
}
