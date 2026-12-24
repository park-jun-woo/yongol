//ff:func feature=mopg type=util control=sequence
//ff:what columnSource — 평범한 결과 열 참조의 출처 테이블 참조(t.col은 한정자로, INSERT RETURNING col은 대상)
package mopg

import "github.com/park-jun-woo/yongol/pkg/schema"

// columnSource returns the table reference a plain result column of st
// comes from, when the statement alone decides it: t.col resolves t among
// the statement's tables, an unqualified col of an INSERT's RETURNING is
// the inserted table. ok is false otherwise (expressions, stars,
// unqualified columns a FROM subquery may supply).
func columnSource(st schema.QueryStmt, c schema.ResultColumn) (schema.TableRef, bool) {
	if c.Column == "" || c.Star {
		return schema.TableRef{}, false
	}
	if c.Table != "" {
		return resolveQualifier(stmtRefs(st), c.Table)
	}
	if st.Kind == schema.StmtInsert && st.Target != nil {
		return *st.Target, true
	}
	return schema.TableRef{}, false
}
