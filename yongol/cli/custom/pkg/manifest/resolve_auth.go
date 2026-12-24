//ff:func feature=manifest type=util control=sequence
//ff:what resolveAuth — 인증 모드·서명 키 변수·SameSite·CSRF·토큰 수명·2FA를 정한다
package manifest

// resolveAuth fills every auth-derived value. Without auth they stay zero.
func resolveAuth(e *Effective, a *Auth) {
	if a == nil {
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
