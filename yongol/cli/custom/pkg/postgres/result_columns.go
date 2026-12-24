//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what resultColumns — SELECT 목록·RETURNING 목록의 항목마다 결과 열을 만든다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// resultColumns converts a target list or RETURNING list.
func resultColumns(qf *queryFile, items []*pg.Node) []schema.ResultColumn {
	var out []schema.ResultColumn
	for _, n := range items {
		if rt := n.GetResTarget(); rt != nil {
			out = append(out, resultColumn(qf, rt))
		}
	}
	return out
}
