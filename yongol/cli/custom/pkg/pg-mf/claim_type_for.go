//ff:func feature=pgmf type=util control=iteration dimension=1
//ff:what claimTypeFor — 열 타입에 맞는 클레임 타입(없으면 "no claim type")
package pgmf

import "github.com/park-jun-woo/yongol/pkg/schema"

// claimTypes are the claim types in the order claimTypeFor tries them.
var claimTypes = []string{"uuid", "string", "int64", "int32", "bool", "[]string"}

// claimTypeFor returns the claim type that fits col (claimTypeFits), or
// "no claim type" when none does.
func claimTypeFor(col schema.Column) string {
	for _, ct := range claimTypes {
		if _, fits := claimTypeFits(ct, col.Type); fits {
			return ct
		}
	}
	return "no claim type"
}
