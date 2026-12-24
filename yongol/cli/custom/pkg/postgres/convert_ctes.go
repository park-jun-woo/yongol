//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what convertCTEs — WITH 멤버마다 이름과 문장을 만든다(쿼리 문장이 아니면 진단)
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertCTEs converts the members of a WITH clause in order. A member
// that is not SELECT/INSERT/UPDATE/DELETE (MERGE, ...) is reported and
// left out.
func convertCTEs(qf *queryFile, w *pg.WithClause) []schema.CTE {
	var out []schema.CTE
	for _, n := range w.GetCtes() {
		c := n.GetCommonTableExpr()
		stmt, ok := convertQueryStmt(qf, c.GetCtequery())
		if !ok {
			qf.report(int(c.GetLocation()), schema.CodeQueryUnsupported, "unsupported WITH member "+nodeKind(c.GetCtequery())+": only SELECT, INSERT, UPDATE and DELETE are modelled")
			continue
		}
		stmt.Pos = qf.pos(cteBodyStart(qf.sourceFile, int(c.GetLocation())))
		out = append(out, schema.CTE{Name: c.GetCtename(), Pos: qf.pos(int(c.GetLocation())), Stmt: stmt})
	}
	return out
}
