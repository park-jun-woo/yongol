//ff:func feature=manifest type=util control=sequence
//ff:what resolveAuth — 인증 모드·서명 키 변수·SameSite·CSRF·토큰 수명·2FA를 정한다(tongmun이면 토큰이 없어 모두 비움)
package manifest

// resolveAuth fills every auth-derived value. Without auth they stay zero,
// and so they do with type tongmun, which issues and reads no token.
func resolveAuth(e *Effective, a *Auth) {
	if a == nil || a.Type == authTongmun {
		return
	}
	e.AuthMode = resolveAuthMode(a)
	e.SecretEnv = stringOr(a.SecretEnv, DefaultSecretEnv)
	e.SameSite = DefaultSameSite
	if a.Cookie != nil {
		e.SameSite = stringOr(a.Cookie.SameSite, DefaultSameSite)
	}
	e.CSRF = a.CSRF == nil || boolOr(a.CSRF.Enabled, true)
	e.MFA = a.MFA != nil && boolOr(a.MFA.Enabled, true)
	e.Tokens = resolveTokens(a, e.MFA)
	e.MFAClaims = resolveMFAClaims(a)
}
