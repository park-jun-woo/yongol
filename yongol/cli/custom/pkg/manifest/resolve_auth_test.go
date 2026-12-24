//ff:func feature=manifest type=test control=sequence
//ff:what resolveAuth — auth 없으면 실효값이 비고, 있으면 모드·키 변수·SameSite·CSRF·2FA를 정한다
package manifest

import "testing"

func TestResolveAuth(t *testing.T) {
	e := &Effective{}
	resolveAuth(e, nil)
	if e.AuthMode != "" || e.SecretEnv != "" || e.SameSite != "" || e.CSRF || e.MFA || e.Tokens != nil || e.MFAClaims != (MFAClaims{}) {
		t.Errorf("no auth must leave everything empty: %+v", e)
	}
	e = &Effective{}
	resolveAuth(e, &Auth{Type: "jwt"})
	if e.AuthMode != ModeBearer || e.SecretEnv != "JWT_SECRET" || e.SameSite != "Lax" || !e.CSRF || e.MFA || len(e.Tokens) != 2 {
		t.Errorf("minimal jwt: %+v", e)
	}
	e = &Effective{}
	resolveAuth(e, &Auth{Cookie: &Cookie{}})
	if e.SameSite != "Lax" {
		t.Errorf("empty cookie block keeps Lax: %q", e.SameSite)
	}
	e = &Effective{}
	resolveAuth(e, &Auth{SecretEnv: "MY_KEY", Cookie: &Cookie{SameSite: "Strict"}, MFA: &MFA{}, Claims: map[string]Claim{"ID": {Key: "uid"}}})
	if e.SecretEnv != "MY_KEY" || e.SameSite != "Strict" || !e.MFA || len(e.Tokens) != 4 || e.MFAClaims.UserID != "uid" {
		t.Errorf("declared: %+v", e)
	}
}
