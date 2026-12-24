//ff:func feature=manifest type=test control=sequence
//ff:what roleKnown — 루트 roles에 선언한 역할과 예약 역할(guest·signed·admin)만 안다
package manifest

import "testing"

func TestRoleKnown(t *testing.T) {
	m := &Manifest{Roles: []Role{{ID: "editor", Desc: "글을 고치는 사용자"}}}
	for id, want := range map[string]bool{"editor": true, "guest": true, "signed": true, "admin": true, "viewer": false, "": false} {
		if got := roleKnown(m, id); got != want {
			t.Errorf("roleKnown(%q) = %v, want %v", id, got, want)
		}
	}
	for _, id := range []string{"", "editor", "guest", "signed", "admin", "editor,guest", "other"} {
		m.Apps = map[string]*App{"site": {Roles: []string{id}}}
		if got := len(md14AppRoles(&input{m: m})) == 0; got != roleKnown(m, id) {
			t.Errorf("MFV-074 changed for %q", id)
		}
	}
}
