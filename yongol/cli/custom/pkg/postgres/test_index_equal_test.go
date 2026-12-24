//ff:func feature=postgres type=test-helper control=sequence
//ff:what testIndexEqual — 시험용: 두 인덱스의 모든 필드(키 목록 포함)가 같은지
package postgres

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// testIndexEqual reports whether a and b agree on every field, comparing
// Parts element by element.
func testIndexEqual(a, b schema.Index) bool {
	return a.Name == b.Name && a.Unique == b.Unique && a.Method == b.Method && a.Where == b.Where && a.Pos == b.Pos && slices.Equal(a.Parts, b.Parts)
}
