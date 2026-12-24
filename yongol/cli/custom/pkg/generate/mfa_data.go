//ff:type feature=generate type=model
//ff:what mfaData — 2단계 인증 값(manifest backend.auth.mfa에 기본값을 적용한 것, op별 제한 토큰 종류)
package generate

// mfaData fills templates/mfa.go.tmpl (internal/mfa) and
// templates/mfa_auth.go.tmpl (the token types of the middleware) from
// manifest backend.auth.mfa with its defaults applied. KeyEnvs are the env
// names of the encryption keys, the current one first. UserClaim, RoleClaim
// and AccountClaim are JWT claim keys, RoleKebab the role's key in
// current-claim. Everyone says that the reserved role signed is required;
// Roles are the other required roles. TokenTypes maps the operations of
// every app that take a restricted token to its type.
type mfaData struct {
	Module         string
	Issuer         string
	KeyEnvs        []string
	PendingSeconds int64
	SetupSeconds   int64
	MaxAttempts    int
	LockoutSeconds int64
	BackupCodes    int
	UserClaim      string
	RoleClaim      string
	RoleKebab      string
	AccountClaim   string
	Everyone       bool
	Roles          []string
	Claims         []claimData
	TokenTypes     map[string]string
}
