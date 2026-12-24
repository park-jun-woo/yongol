//ff:func feature=tgmo type=util control=selection
//ff:what useTarget — 매개변수 자리 하나의 꼴(형 변환·LIMIT은 그대로, 대상 열·열 참조는 DDL 열 형으로, 못 찾으면 모름)
package tgmo

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// useTarget returns the target kind of one use: the fixed kind of a cast
// or LIMIT, else the columnTarget of the DDL column it is bound to (the
// INSERT/UPDATE target's column, or the column reference refColumn
// resolves). targetUnknown when the column is not found.
func useTarget(u paramUse, q *schema.Query, tables []schema.Table, opaque bool) targetKind {
	var c *schema.Column
	switch {
	case u.Fixed:
		return u.Kind
	case u.Table != "":
		if t := tableNamed(tables, u.Schema, u.Table); t != nil {
			c = t.Column(strings.ToLower(u.Column))
		}
	default:
		c = refColumn(q, tables, u.Qual, u.Column, opaque)
	}
	if c == nil {
		return targetUnknown
	}
	return columnTarget(*c)
}
