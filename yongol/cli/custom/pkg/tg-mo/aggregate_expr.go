//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what aggregateExpr — 결과 식이 집계 함수 호출(COALESCE로 감싼 것 포함)인가
package tgmo

import "strings"

// aggregates are the PostgreSQL aggregate functions that give one value
// for any number of input rows.
var aggregates = []string{"count(", "sum(", "avg(", "min(", "max(", "bool_and(", "bool_or(", "every(", "array_agg(", "string_agg(", "json_agg(", "jsonb_agg(", "json_object_agg(", "jsonb_object_agg("}

// aggregateExpr reports whether expr is an aggregate call, as written or
// as the first argument of COALESCE.
func aggregateExpr(expr string) bool {
	e := strings.ToLower(strings.TrimSpace(expr))
	e = strings.TrimSpace(strings.TrimPrefix(e, "coalesce("))
	for _, a := range aggregates {
		if strings.HasPrefix(e, a) {
			return true
		}
	}
	return false
}
