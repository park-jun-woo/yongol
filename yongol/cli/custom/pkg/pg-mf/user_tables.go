//ff:func feature=pgmf type=util control=iteration dimension=1
//ff:what userTables — user_table 이름(table 또는 schema.table)인 DDL 테이블 정의들(DB 이름 순)
package pgmf

import "github.com/park-jun-woo/yongol/pkg/schema"

// userTables returns the definitions of the table name names, written as
// the DDL folds it (table) or schema-qualified (schema.table), from the
// tables indexed by name. An empty name has no definitions.
func userTables(byName map[string][]schema.Table, name string) []schema.Table {
	if name == "" {
		return nil
	}
	var out []schema.Table
	for _, t := range byName[tableName(name)] {
		if name == t.Name || name == t.Schema+"."+t.Name {
			out = append(out, t)
		}
	}
	return out
}
