//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what selectValues — INSERT의 SELECT가 내는 값 식(VALUES 행, SELECT 목록, 집합 연산 양쪽)을 모은다
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// selectValues returns the value expressions of the query an INSERT
// takes its rows from: every VALUES row item, the SELECT list, and both
// sides of a set operation. Nil gives none.
func selectValues(s *pg.SelectStmt) []*pg.Node {
	if s == nil {
		return nil
	}
	out := append([]*pg.Node{}, s.GetTargetList()...)
	for _, row := range s.GetValuesLists() {
		out = append(out, row.GetList().GetItems()...)
	}
	out = append(out, selectValues(s.GetLarg())...)
	return append(out, selectValues(s.GetRarg())...)
}
