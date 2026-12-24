//ff:func feature=generate type=rule control=iteration dimension=2
//ff:what checkSQLCConfig — DB 폴더 sqlc.yaml의 sql 항목마다 sql_package pgx/v5(PGV-012)·schema에 "."(PGL-002)·queries가 models/<featureId> 폴더를 모두 덮는지(PGL-003)
package generate

import (
	"path/filepath"
	"slices"
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSQLCConfig checks every sql entry of <dbDir>/sqlc.yaml (legacy
// Q-11, D-5, D-6): gen.go.sql_package is pgx/v5 (PGV-012), schema
// includes "." so sqlc reads the DDL of the folder (PGL-002), and queries
// covers every models/<featureId> folder (PGL-003). A missing or
// unreadable sqlc.yaml is left to the generation itself.
func checkSQLCConfig(dbDir string) []diagnostic.Diagnostic {
	entries, err := sqlcEntries(dbDir)
	if err != nil {
		return nil
	}
	file := filepath.Join(dbDir, "sqlc.yaml")
	diag := func(code, msg string) diagnostic.Diagnostic {
		level, _ := diagnostic.CodeLevel(code)
		return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: file}, Phase: diagnostic.PhaseValidate, Level: level, Code: code, Message: msg}
	}
	features := featureDirs(dbDir)
	var diags []diagnostic.Diagnostic
	for i, e := range entries {
		at := "sql[" + strconv.Itoa(i) + "]"
		ctx := tangine.NewContext()
		ctx.Set("sqlPackage", e.SQLPackage)
		if score, _ := policy.CheckingPGV012(ctx, nil); score > 0 {
			diags = append(diags, diag(schema.CodeSQLCPackage, at+" gen.go.sql_package is "+strconv.Quote(e.SQLPackage)+", want \"pgx/v5\""))
		}
		schemaCtx := tangine.NewContext()
		schemaCtx.Set("includesRoot", slices.ContainsFunc(e.Schema, func(p string) bool { return filepath.Clean(p) == "." }))
		if score, _ := policy.CheckingPGL002(schemaCtx, nil); score > 0 {
			diags = append(diags, diag(schema.CodeSQLCSchema, at+" schema does not include \".\" (the DDL of the database folder)"))
		}
		for _, f := range features {
			if !pathCovered(f, e.Queries) {
				diags = append(diags, diag(schema.CodeSQLCQueries, at+" queries does not cover "+f))
			}
		}
	}
	return diags
}
