//ff:func feature=ftpg type=rule control=iteration dimension=1
//ff:what FTPGV-001 — features tables 키에 그 이름의 DDL 테이블이 어느 DB에도 없음(위치: tables 키)
package ftpg

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/ft-pg/internal/ftpg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// ftpgv001UnknownTable finds features tables keys that name no DDL table
// of any database.
func ftpgv001UnknownTable(in *input) []finding {
	var out []finding
	for _, k := range sortedKeys(in.Features.Tables) {
		ctx := tangine.NewContext()
		ctx.Set("definitions", len(in.Tables[k]))
		if score, _ := policy.CheckingFTPGV001(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: featuresPos(in.Features, "tables."+k), Message: fmt.Sprintf("features table %q has no DDL table of that name in any database (specs/dbs/<DB>/*.sql)", k), Advice: fmt.Sprintf("Add CREATE TABLE %s to a DDL file of specs/dbs/<DB>/, or rename the features table key to the DDL table name", k)})
	}
	return out
}
