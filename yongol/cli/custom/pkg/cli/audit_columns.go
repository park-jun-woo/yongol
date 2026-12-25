//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditColumns — DDL 열을 이름순 감사 항목으로 옮긴다. 기본값과 주석은 싣지 않는다
package cli

import (
	"cmp"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func auditColumns(columns []schema.Column) ([]auditColumn, error) {
	out := make([]auditColumn, 0, len(columns))
	for _, c := range columns {
		if err := cmp.Or(auditName("column", c.Name), auditName("column type", c.RawType)); err != nil {
			return nil, err
		}
		out = append(out, auditColumn{Name: c.Name, Type: c.RawType, Nullable: !c.NotNull})
	}
	slices.SortFunc(out, func(a, b auditColumn) int { return cmp.Compare(a.Name, b.Name) })
	return out, nil
}
