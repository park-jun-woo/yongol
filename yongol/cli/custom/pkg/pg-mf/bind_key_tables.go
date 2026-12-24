//ff:func feature=pgmf type=util control=iteration dimension=1
//ff:what input.bindKeyTables — user_table을 만드는 DB 가운데 API 키 테이블도 만드는 DB와 그 정의, sqlc.yaml이 없는 DB를 찾아 둔다
package pgmf

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// bindKeyTables fills KeyTables, KeyDBs and NoSQLC from the databases dbs
// of tables. Without the user_table (PGMFV-001) any database that creates
// the key table counts.
func (in *input) bindKeyTables(dbs []string, tables map[string][]schema.Table, sqlc []string) {
	if in.Auth.APIKey == nil {
		return
	}
	for _, db := range dbs {
		byName := map[string][]schema.Table{}
		for _, t := range tables[db] {
			byName[t.Name] = append(byName[t.Name], t)
		}
		keys := userTables(byName, in.Auth.APIKey.Table)
		if len(keys) == 0 || len(in.UserTables) > 0 && len(userTables(byName, in.Auth.UserTable)) == 0 {
			continue
		}
		in.KeyTables, in.KeyDBs = append(in.KeyTables, keys...), append(in.KeyDBs, db)
		if !slices.Contains(sqlc, db) {
			in.NoSQLC = append(in.NoSQLC, db)
		}
	}
}
