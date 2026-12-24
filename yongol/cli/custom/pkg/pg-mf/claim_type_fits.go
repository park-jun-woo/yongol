//ff:func feature=pgmf type=util control=selection
//ff:what claimTypeFits — 클레임 타입(uuid·string·int64·int32·bool·[]string)이 DDL 열 타입에 맞는지. 클레임 타입이 아니면 known=false
package pgmf

import "github.com/park-jun-woo/yongol/pkg/schema"

// claimTypeFits reports whether a column of type t holds the values of a
// claim of type claimType: uuid ← UUID, string ← a character type,
// int64 ← BIGINT (BIGSERIAL), int32 ← INTEGER (SERIAL), bool ← BOOLEAN,
// []string ← a one-dimensional character array (TEXT[]). known is false
// for any other claim type.
func claimTypeFits(claimType string, t schema.Type) (known, fits bool) {
	switch claimType {
	case "uuid":
		return true, t.Kind == schema.KindUUID && t.ArrayDims == 0
	case "string":
		return true, t.Kind == schema.KindString && t.ArrayDims == 0
	case "int64":
		return true, t.Kind == schema.KindInteger && t.Bits == 64 && t.ArrayDims == 0
	case "int32":
		return true, t.Kind == schema.KindInteger && t.Bits == 32 && t.ArrayDims == 0
	case "bool":
		return true, t.Kind == schema.KindBoolean && t.ArrayDims == 0
	case "[]string":
		return true, t.Kind == schema.KindString && t.ArrayDims == 1
	}
	return false, false
}
