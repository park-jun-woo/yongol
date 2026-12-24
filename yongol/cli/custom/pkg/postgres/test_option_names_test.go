//ff:func feature=postgres type=test-helper control=iteration dimension=1
//ff:what testOptionNames — 시험용: 미지원 절 목록의 전체 이름과 set인 이름을 순서대로 나눠 돌려준다
package postgres

// testOptionNames returns the names of all opts and, separately, the
// names of those that are set, both in order.
func testOptionNames(opts []option) (names, set []string) {
	for _, o := range opts {
		names = append(names, o.name)
		if o.set {
			set = append(set, o.name)
		}
	}
	return names, set
}
