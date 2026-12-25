//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditTables — DDL 테이블을 스키마·이름순 감사 항목으로 옮긴다
package cli

import (
	"cmp"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func auditTables(tables []schema.Table) ([]auditTable, error) {
	out := make([]auditTable, 0, len(tables))
	for _, t := range tables {
		if err := cmp.Or(auditName("schema", t.Schema), auditName("table", t.Name)); err != nil {
			return nil, err
		}
		columns, err := auditColumns(t.Columns)
		if err != nil {
			return nil, err
		}
		out = append(out, auditTable{Schema: t.Schema, Name: t.Name, Columns: columns})
	}
	slices.SortFunc(out, func(a, b auditTable) int {
		return cmp.Or(cmp.Compare(a.Schema, b.Schema), cmp.Compare(a.Name, b.Name))
	})
	return out, nil
}
