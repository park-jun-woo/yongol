//ff:func feature=postgres type=util control=sequence
//ff:what modAt — 수정자 목록의 i번째 값(없으면 0)
package postgres

// modAt returns mods[i], or 0 when there is no such modifier.
func modAt(mods []int, i int) int {
	if i >= len(mods) {
		return 0
	}
	return mods[i]
}
