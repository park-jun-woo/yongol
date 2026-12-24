//ff:func feature=tgmo type=util control=sequence
//ff:what addKind — 이름별 값 꼴 표에 하나를 더한다(squash 이름, 이미 다른 꼴이면 모름)
package tgmo

// addKind records kind k for field name in m, keyed by squashed name;
// a name already recorded with another kind becomes valueUnknown.
func addKind(m map[string]valueKind, name string, k valueKind) {
	key := squash(name)
	if old, seen := m[key]; seen && old != k {
		k = valueUnknown
	}
	m[key] = k
}
