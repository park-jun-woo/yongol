//ff:func feature=postgres type=parser control=selection
//ff:what fkAction — pg_query 참조 동작 코드(a r c n d)를 동작 이름으로
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// fkAction maps pg_query's referential action code to an FK* constant.
// "a" (and an empty code) is NO ACTION, PostgreSQL's default.
func fkAction(code string) string {
	switch code {
	case "r":
		return schema.FKRestrict
	case "c":
		return schema.FKCascade
	case "n":
		return schema.FKSetNull
	case "d":
		return schema.FKSetDefault
	}
	return schema.FKNoAction
}
