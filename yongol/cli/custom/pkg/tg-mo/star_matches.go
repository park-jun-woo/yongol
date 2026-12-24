//ff:func feature=tgmo type=util control=iteration dimension=2
//ff:what starMatches — 결과의 *·t.* 가 펼치는 열 중 kebab 이름이 sub인 것들의 값 꼴(펼칠 테이블을 모르면 모름 하나)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// starMatches returns the value kinds of the columns named sub (in
// kebab-case) that result column c, a * or t.*, expands to. When the
// tables it expands are not known (an unknown qualifier, a WITH member,
// a subquery or function in FROM) it returns one valueUnknown, so the
// key counts as found but not judged.
func starMatches(q *schema.Query, tables []schema.Table, c schema.ResultColumn, sub string, opaque bool) []valueKind {
	var ts []*schema.Table
	ok := false
	if c.Table != "" {
		t := qualTable(q, tables, c.Table)
		ts, ok = []*schema.Table{t}, t != nil
	} else if !opaque && len(q.With) == 0 {
		ts, ok = starTables(q, tables)
	}
	if !ok {
		return []valueKind{valueUnknown}
	}
	var out []valueKind
	for _, t := range ts {
		for _, col := range t.Columns {
			if kebabName(col.Name) == sub {
				out = append(out, columnValue(col))
			}
		}
	}
	return out
}
