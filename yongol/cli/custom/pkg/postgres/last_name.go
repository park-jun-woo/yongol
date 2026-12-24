//ff:func feature=postgres type=util control=sequence
//ff:what lastName — 이름 목록(pg_catalog.varchar, now 등)의 마지막 이름을 소문자로 돌려준다
package postgres

import (
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// lastName returns the last name of a qualified name list (a type name or
// a function name), lowercased; "" for an empty list.
func lastName(names []*pg.Node) string {
	if len(names) == 0 {
		return ""
	}
	return strings.ToLower(names[len(names)-1].GetString_().GetSval())
}
