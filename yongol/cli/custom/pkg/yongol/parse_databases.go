//ff:func feature=orchestrator type=parser control=iteration dimension=1
//ff:what parseDatabases — dbs/ 아래 폴더마다 DB 하나: 바로 아래 DDL과 models/의 쿼리를 읽고, 쿼리 이름은 모든 DB를 통틀어 유일(MOV-001)
package yongol

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseDatabases reads every database of the specs directory: each folder
// dbs/<name>/ is one PostgreSQL database named after the folder, its DDL
// the *.sql files directly inside (postgres.ParseDir) and its queries
// models/<featureId>/*.sql (postgres.ParseQueryDir; an absent models/ is
// no queries). A query belongs to the database of its folder, so query and
// model names carry no database alias; a name already used by an earlier
// database (folder name order) is MOV-001 and the later query is dropped.
// An absent dbs/ is no database. The diagnostics go to fs.ParseDiagnostics.
func parseDatabases(fs *Fullstack) map[string]*Database {
	out := map[string]*Database{}
	names, diags := databaseNames(filepath.Join(fs.SpecsDir, dbsDir))
	fs.ParseDiagnostics = append(fs.ParseDiagnostics, diags...)
	seen := map[string]diagnostic.Pos{}
	for _, name := range names {
		dir := filepath.Join(fs.SpecsDir, dbsDir, name)
		tables, diags := postgres.ParseDir(dir)
		fs.ParseDiagnostics = append(fs.ParseDiagnostics, diags...)
		db := &Database{Name: name, Dialect: schema.DialectPostgres, Tables: tables}
		out[name] = db
		if presenceOf(filepath.Join(dir, modelsDir)) == SSOTAbsent {
			continue
		}
		queries, diags := postgres.ParseQueryDir(filepath.Join(dir, modelsDir))
		db.Queries, diags = uniqueQueries(queries, diags, seen)
		fs.ParseDiagnostics = append(fs.ParseDiagnostics, diags...)
	}
	return out
}
