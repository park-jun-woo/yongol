//ff:func feature=generate type=rule control=selection
//ff:what checkSQLCMissing — 쿼리가 있는 DB 폴더에 sqlc.yaml이 없으면 PGV-013(생성기가 internal/db를 조용히 건너뛰지 않게)
package generate

import (
	"os"
	"path/filepath"
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSQLCMissing reports PGV-013 (legacy D-4) when the database folder
// dbDir holds model queries (queries of them) but no sqlc.yaml: generateDB would skip
// sqlc and leave every call to those queries without generated code. A
// database without queries needs no sqlc.yaml; an unreadable one is left
// to the generation itself.
func checkSQLCMissing(dbDir string, queries int) []diagnostic.Diagnostic {
	file := filepath.Join(dbDir, "sqlc.yaml")
	_, err := os.Stat(file)
	ctx := tangine.NewContext()
	ctx.Set("missing", isNotExist(err))
	ctx.Set("queries", queries)
	if score, _ := policy.CheckingPGV013(ctx, nil); score <= 0 {
		return nil
	}
	return []diagnostic.Diagnostic{{
		Pos:     diagnostic.Pos{File: file},
		Phase:   diagnostic.PhaseValidate,
		Level:   diagnostic.LevelCheck,
		Code:    schema.CodeSQLCMissing,
		Message: "no sqlc.yaml in " + dbDir + ", but its models hold " + strconv.Itoa(queries) + " queries; yongl gen would generate no code for them",
		Advice:  "create sqlc.yaml (version \"2\": engine postgresql, schema ., queries models, gen.go.sql_package pgx/v5, gen.go.out the backend's internal/db)",
	}}
}
