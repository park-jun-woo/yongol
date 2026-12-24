//ff:func feature=postgres type=parser control=selection
//ff:what identityKind — pg_query generated_when 코드(a/d)를 identity 종류로
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// identityKind maps pg_query's generated_when code to an identity kind:
// "a" is ALWAYS, anything else ("d") BY DEFAULT.
func identityKind(when string) string {
	switch when {
	case "a":
		return schema.IdentityAlways
	}
	return schema.IdentityByDefault
}
