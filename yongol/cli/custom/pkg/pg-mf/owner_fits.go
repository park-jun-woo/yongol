//ff:func feature=pgmf type=util control=iteration dimension=1
//ff:what ownerFits — user_id 열의 형이 user_table의 ID 클레임 열과 같은지. 그 열이 없으면 참(PGMFV-002)
package pgmf

import "github.com/park-jun-woo/yongol/pkg/schema"

// ownerFits reports whether c has the type of the column key of a
// definition in users. Without such a column there is nothing to compare.
func ownerFits(c schema.Column, users []schema.Table, key string) bool {
	found := false
	for _, t := range users {
		id, ok := columnOf(t, key)
		if ok && id.Type.Kind == c.Type.Kind && id.Type.Bits == c.Type.Bits && id.Type.ArrayDims == c.Type.ArrayDims {
			return true
		}
		found = found || ok
	}
	return !found
}
