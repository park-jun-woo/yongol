//ff:func feature=pgmf type=util control=sequence
//ff:what keyColumns — API 키 테이블에 필요한 열 여섯과 저마다의 꼴
package pgmf

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// keyColumns lists what the generated lookup reads from the API key table:
// the id that becomes api-key-id, the owner (of the type of the ID claim's
// user_table column), the hash it searches by, the scopes, and the two
// times that end a key.
func keyColumns(a *manifest.Auth, users []schema.Table) []keyColumn {
	kinds := []schema.TypeKind{schema.KindInteger, schema.KindUUID, schema.KindString}
	return []keyColumn{
		{"id", "an integer, UUID or text column", func(_ schema.Table, c schema.Column) bool {
			return slices.Contains(kinds, c.Type.Kind) && c.Type.ArrayDims == 0
		}},
		{"user_id", "NOT NULL with the type of the ID claim's user_table column", func(_ schema.Table, c schema.Column) bool {
			return c.NotNull && ownerFits(c, users, a.Claims["ID"].Key)
		}},
		{"key_hash", "TEXT NOT NULL (at least 64 characters) and UNIQUE by itself", func(t schema.Table, c schema.Column) bool {
			text := c.Type.Kind == schema.KindString && c.Type.ArrayDims == 0 && (c.Type.Length == 0 || c.Type.Length >= 64)
			return text && c.NotNull && uniqueAlone(t, c.Name)
		}},
		{"scopes", "TEXT[] NOT NULL", func(_ schema.Table, c schema.Column) bool {
			return c.Type.Kind == schema.KindString && c.Type.ArrayDims == 1 && c.NotNull
		}},
		{"expires_at", "TIMESTAMPTZ", func(_ schema.Table, c schema.Column) bool {
			return isInstant(c)
		}},
		{"revoked_at", "TIMESTAMPTZ that may be NULL", func(_ schema.Table, c schema.Column) bool {
			return isInstant(c) && !c.NotNull
		}},
	}
}
