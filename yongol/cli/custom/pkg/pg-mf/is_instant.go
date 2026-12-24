//ff:func feature=pgmf type=util control=sequence
//ff:what isInstant — 열이 시간대 있는 시각 하나(TIMESTAMPTZ)인지
package pgmf

import "github.com/park-jun-woo/yongol/pkg/schema"

func isInstant(c schema.Column) bool {
	return c.Type.Kind == schema.KindTimestamp && c.Type.TimeZone && c.Type.ArrayDims == 0
}
