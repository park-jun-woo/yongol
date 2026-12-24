//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what starTables — 한정어 없는 *가 펼치는 DDL 테이블(INSERT·UPDATE·DELETE 대상, FROM·JOIN 순), 하나라도 DDL 테이블이 아니면 거짓
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// starTables returns the DDL tables an unqualified * of q's result
// expands: the INSERT/UPDATE/DELETE target, then the FROM and JOIN
// tables. ok is false when one of them is a WITH member or not in the
// DDL.
func starTables(q *schema.Query, tables []schema.Table) ([]*schema.Table, bool) {
	refs := q.Stmt.From
	if q.Stmt.Target != nil {
		refs = append([]schema.TableRef{*q.Stmt.Target}, refs...)
	}
	var out []*schema.Table
	for _, r := range refs {
		t := tableNamed(tables, r.Schema, r.Name)
		if t == nil || cteNamed(q, r.Name) {
			return nil, false
		}
		out = append(out, t)
	}
	return out, len(out) > 0
}
