//ff:func feature=postgres type=util control=selection
//ff:what setOpName — 집합 연산 종류 이름(union, intersect, except, 없으면 "")
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// setOpName names a SELECT's set operation, "" for a plain SELECT.
func setOpName(op pg.SetOperation) string {
	switch op {
	case pg.SetOperation_SETOP_UNION:
		return "union"
	case pg.SetOperation_SETOP_INTERSECT:
		return "intersect"
	case pg.SetOperation_SETOP_EXCEPT:
		return "except"
	}
	return ""
}
