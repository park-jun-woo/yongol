//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what finalizeTables — 합친 테이블을 (schema, 이름) 순으로 마무리 검사하고, 테이블 사이 검사(DEFAULT 0 외래키의 0 행)까지 하고 목록으로 낸다
package postgres

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// finalizeTables checks every merged table (see finalizeTable), then the
// checks across tables (checkZeroDefaults), and returns the tables sorted
// by (Schema, Name).
func finalizeTables(tables map[string]*schema.Table, diags []diagnostic.Diagnostic) ([]schema.Table, []diagnostic.Diagnostic) {
	keys := make([]string, 0, len(tables))
	for k := range tables {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	out := make([]schema.Table, 0, len(keys))
	for _, k := range keys {
		diags = append(diags, finalizeTable(tables[k])...)
		out = append(out, *tables[k])
	}
	return out, append(diags, checkZeroDefaults(out)...)
}
