//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditRowWrites — INSERT 한 행의 값들을 같은 자리의 적힌 열에 묶는다(개수가 다르거나 *가 있으면 자리를 모르므로 없음)
package cli

import pg "github.com/pganalyze/pg_query_go/v6"

// auditRowWrites pairs values with the written columns of x by position.
// It gives nil when the counts differ (an INSERT without a column list
// included) or a value is a star, which stands for several columns. A
// column written with a field or subscript is left out.
func auditRowWrites(x *pg.InsertStmt, values []*pg.Node) []auditWrite {
	if len(values) != len(x.GetCols()) {
		return nil
	}
	var out []auditWrite
	for i, c := range x.GetCols() {
		if auditStar(values[i]) {
			return nil
		}
		if rt := c.GetResTarget(); len(rt.GetIndirection()) == 0 {
			out = append(out, auditWrite{Table: x.GetRelation(), Column: rt.GetName(), Value: values[i]})
		}
	}
	return out
}
