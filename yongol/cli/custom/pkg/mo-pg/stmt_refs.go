//ff:func feature=mopg type=util control=sequence
//ff:what stmtRefs — 문장의 대상 테이블과 FROM·JOIN 테이블
package mopg

import "github.com/park-jun-woo/yongol/pkg/schema"

// stmtRefs returns the tables of st its result columns can come from: the
// INSERT/UPDATE/DELETE target, then the FROM and JOIN tables.
func stmtRefs(st schema.QueryStmt) []schema.TableRef {
	var out []schema.TableRef
	if st.Target != nil {
		out = append(out, *st.Target)
	}
	return append(out, st.From...)
}
