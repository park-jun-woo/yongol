//ff:func feature=manifest type=util control=sequence
//ff:what resolveTokens — 토큰 종류마다 실효 수명(access, refresh, 2FA가 켜지면 mfa_pending·mfa_setup)
package manifest

// resolveTokens lists the token kinds the generated server issues with
// their effective lifetimes.
func resolveTokens(a *Auth, mfa bool) []Token {
	ts := []Token{
		{Kind: TokenAccess, TTL: stringOr(a.AccessTokenTTL, DefaultAccessTokenTTL), Path: "backend.auth.access_token_ttl"},
		{Kind: TokenRefresh, TTL: stringOr(a.RefreshTokenTTL, DefaultRefreshTokenTTL), Restricted: true, Path: "backend.auth.refresh_token_ttl"},
	}
	if !mfa {
		return ts
	}
	return append(ts,
		Token{Kind: TokenMFAPending, TTL: stringOr(a.MFA.PendingTTL, DefaultMFAPendingTTL), Restricted: true, Path: "backend.auth.mfa.pending_ttl"},
		Token{Kind: TokenMFASetup, TTL: stringOr(a.MFA.SetupTTL, DefaultMFASetupTTL), Restricted: true, Path: "backend.auth.mfa.setup_ttl"},
	)
}
