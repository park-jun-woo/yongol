//ff:func feature=manifest type=test control=sequence
//ff:what resolveMFAClaims — 명시 값 우선, 없으면 ID / Role·Roles / Email 필드의 키
package manifest

import "testing"

func TestResolveMFAClaims(t *testing.T) {
	claims := map[string]Claim{"ID": {Key: "uid"}, "Role": {Key: "role"}, "Roles": {Key: "roles"}, "Email": {Key: "email"}}
	got := resolveMFAClaims(&Auth{Claims: claims})
	if got != (MFAClaims{UserID: "uid", Role: "role", Account: "email"}) {
		t.Errorf("from claims (no mfa block): %+v", got)
	}
	got = resolveMFAClaims(&Auth{Claims: map[string]Claim{"Roles": {Key: "roles"}}})
	if got != (MFAClaims{Role: "roles"}) {
		t.Errorf("Roles used when Role is absent: %+v", got)
	}
	got = resolveMFAClaims(&Auth{})
	if got != (MFAClaims{}) {
		t.Errorf("unresolvable keys stay empty: %+v", got)
	}
	got = resolveMFAClaims(&Auth{Claims: claims, MFA: &MFA{UserIDClaim: "u", RoleClaim: "r", AccountClaim: "a"}})
	if got != (MFAClaims{UserID: "u", Role: "r", Account: "a"}) {
		t.Errorf("explicit values win: %+v", got)
	}
}
