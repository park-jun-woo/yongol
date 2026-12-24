//ff:func feature=manifest type=helper control=iteration dimension=1
//ff:what roleNames — 예약 역할과 선언한 역할 이름을 모은다
package manifest

func roleNames(m *Manifest) []string {
	names := sortedKeys(reservedRoles)
	for _, r := range m.Roles {
		names = append(names, r.ID)
	}
	return names
}
