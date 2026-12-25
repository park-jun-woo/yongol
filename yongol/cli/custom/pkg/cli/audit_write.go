//ff:type feature=cli type=model
//ff:what auditWrite — SQL이 값 하나를 저장하는 자리(대상 테이블, 열 이름, 값 식)
package cli

import pg "github.com/pganalyze/pg_query_go/v6"

// auditWrite is one value a statement stores: Value goes to the column
// Column of the relation Table.
type auditWrite struct {
	Table  *pg.RangeVar
	Column string
	Value  *pg.Node
}
