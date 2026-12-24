//ff:type feature=manifest type=model
//ff:what TokenKind — 토큰 종류(access, refresh, 2FA 대기·설정 제한 토큰)
package manifest

// TokenKind is the purpose of a token, carried in its "typ" claim. Only an
// access token authorises API calls; the others are accepted by exactly one
// flow each.
type TokenKind string

// Token kinds.
const (
	TokenAccess     TokenKind = "access"      // API calls
	TokenRefresh    TokenKind = "refresh"     // the refresh endpoint only
	TokenMFAPending TokenKind = "mfa_pending" // 2FA verification after the password step only
	TokenMFASetup   TokenKind = "mfa_setup"   // 2FA enrolment only
)
