//ff:func feature=pgmf type=util control=iteration dimension=1
//ff:what claimColumn — user_table 정의들에서 클레임 키의 열(처음 찾은 것)과, 어느 정의의 열이 클레임 타입에 맞는지. 판정할 수 없으면 found=false
package pgmf

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
)

func claimColumn(defs []schema.Table, key string) (col schema.Column, types []string) {
	for _, t := range defs {
		x, ok := columnOf(t, key)
		if !ok {
			continue
		}
		if len(types) == 0 {
			col = x
		}
		types = append(types, claimTypeFor(x))
	}
	return col, types
}
