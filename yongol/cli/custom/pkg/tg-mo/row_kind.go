//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what rowKind — do 출력 키(하위 키 sub)의 값 꼴(그 키에 쓰는 것이 모두 모델 결과이고 꼴이 같을 때만)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// rowKind returns the value kind of a context key (and its sub key sub)
// written by writers (keyWriters): known only when every write is a model
// query result and all give the same kind (queryResultKind against the
// DDL tables of each query's database).
func rowKind(writers []*schema.Query, sub string, tables map[*schema.Query][]schema.Table) valueKind {
	out := valueUnknown
	for i, q := range writers {
		if q == nil {
			return valueUnknown
		}
		k := queryResultKind(q, tables[q], sub)
		if i > 0 && k != out {
			return valueUnknown
		}
		out = k
	}
	return out
}
