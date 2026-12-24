//ff:func feature=manifest type=util control=sequence
//ff:what resolveMFAClaims — 2FA가 읽을 클레임 키: 명시 값, 없으면 ID / Role·Roles / Email 필드의 키
package manifest

// resolveMFAClaims resolves the claim keys of the 2FA flow. An explicit
// mfa.*_claim wins; otherwise the key of the claim field ID, Role or Roles,
// and Email is used. Unresolvable keys stay empty (MFV-032 reports them).
func resolveMFAClaims(a *Auth) MFAClaims {
	var m MFA
	if a.MFA != nil {
		m = *a.MFA
	}
	return MFAClaims{
		UserID:  stringOr(m.UserIDClaim, a.Claims["ID"].Key),
		Role:    stringOr(m.RoleClaim, stringOr(a.Claims["Role"].Key, a.Claims["Roles"].Key)),
		Account: stringOr(m.AccountClaim, a.Claims["Email"].Key),
	}
}
