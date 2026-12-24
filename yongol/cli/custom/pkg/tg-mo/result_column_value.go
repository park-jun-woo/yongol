//ff:func feature=tgmo type=util control=sequence
//ff:what resultColumnValue — 결과 열 하나(평범한 열 참조일 때만)의 DDL 열 값 꼴, 식이거나 열을 못 찾으면 모름
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// resultColumnValue returns the value kind of result column c of q: the
// columnValue of the DDL column it references when c is a plain column
// reference (col, t.col), else valueUnknown.
func resultColumnValue(q *schema.Query, tables []schema.Table, c schema.ResultColumn, opaque bool) valueKind {
	if c.Column == "" || c.Star {
		return valueUnknown
	}
	col := refColumn(q, tables, c.Table, c.Column, opaque)
	if col == nil {
		return valueUnknown
	}
	return columnValue(*col)
}
