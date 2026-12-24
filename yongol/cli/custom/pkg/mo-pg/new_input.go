//ff:func feature=mopg type=util control=iteration dimension=1
//ff:what newInput — DB별 DDL 테이블과 모델 쿼리를 둘 다 있는 DB만 이름 순으로 규칙 입력에 펼친다
package mopg

import (
	"slices"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// newInput pairs tables and queries by database name. A database missing
// from either map is not judged: without DDL nothing can be looked up,
// without a models folder nothing is used.
func newInput(tables map[string][]schema.Table, queries map[string][]schema.Query) *input {
	in := &input{}
	for name, qs := range queries {
		ts, ok := tables[name]
		if !ok {
			continue
		}
		in.DBs = append(in.DBs, database{Name: name, Tables: ts, Queries: qs})
	}
	slices.SortFunc(in.DBs, func(a, b database) int { return strings.Compare(a.Name, b.Name) })
	return in
}
