//ff:func feature=manifest type=helper control=iteration dimension=1
//ff:what roleKnown — 역할 id가 루트 roles에 선언됐거나 예약 역할(guest·signed·admin)이다
package manifest

// roleKnown reports whether id is a role of the project: declared under
// the root roles, or reserved (reservedRoles).
func roleKnown(m *Manifest, id string) bool {
	if _, ok := reservedRoles[id]; ok {
		return true
	}
	for _, r := range m.Roles {
		if r.ID == id {
			return true
		}
	}
	return false
}
