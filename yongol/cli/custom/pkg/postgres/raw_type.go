//ff:func feature=postgres type=util control=sequence
//ff:what rawType — 정규 타입 이름·수정자·배열 차원을 "varchar(255)[]" 꼴로 쓴다
package postgres

import "strings"

// rawType spells a canonical type: name, then "(m1,m2)" when there are
// modifiers, then "[]" per array dimension.
func rawType(name string, mods []int, dims int) string {
	s := name
	if len(mods) > 0 {
		s += "(" + joinInts(mods) + ")"
	}
	return s + strings.Repeat("[]", dims)
}
