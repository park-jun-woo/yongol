//ff:func feature=mopg type=util control=iteration dimension=1
//ff:what unknownTables — 쿼리 하나의 테이블 참조 가운데 그 DB DDL에 없는 것(WITH 멤버·카탈로그 제외)
package mopg

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/mo-pg/internal/mopg"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// unknownTables finds the table references of q that no table of db
// defines. WITH members and catalog tables are not DDL tables.
func unknownTables(db database, q schema.Query) []finding {
	ctes := cteNames(q)
	var tables []string
	for _, t := range db.Tables {
		tables = append(tables, tableKey(t))
	}
	var out []finding
	for _, r := range q.Tables {
		ctx := tangine.NewContext()
		ctx.Set("table", refKey(r))
		ctx.Set("tables", tables)
		ctx.Set("cte", isCTERef(r, ctes))
		ctx.Set("catalog", isCatalogRef(r))
		if score, _ := policy.CheckingMOPGV001(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: r.Pos, Message: fmt.Sprintf("query %s names table %s, which the DDL of database %s does not create", q.Name, refKey(r), db.Name), Advice: "Name a table of dbs/" + db.Name + "/ or add its CREATE TABLE there"})
	}
	return out
}
