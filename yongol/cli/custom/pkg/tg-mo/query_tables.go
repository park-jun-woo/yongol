//ff:func feature=tgmo type=util control=iteration dimension=2
//ff:what queryTables — 모든 DB의 쿼리(포인터)마다 그 DB의 DDL 테이블
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// queryTables maps every query of queries (by pointer into the slices,
// as queryIndex binds them) to the DDL tables of its database.
func queryTables(queries map[string][]schema.Query, tables map[string][]schema.Table) map[*schema.Query][]schema.Table {
	out := map[*schema.Query][]schema.Table{}
	for db, qs := range queries {
		for i := range qs {
			out[&qs[i]] = tables[db]
		}
	}
	return out
}
