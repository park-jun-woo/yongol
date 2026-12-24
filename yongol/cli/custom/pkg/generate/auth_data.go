//ff:type feature=generate type=model
//ff:what authData — 인증 미들웨어·main의 auth 설정 값(manifest backend.auth)
package generate

// authData fills the auth parts of the generated main and middleware from
// manifest backend.auth: the secret env name, token lifetimes (Go
// durations as written), transport mode, claims, the current-claim keys of
// the role claims (Role, Roles: the app roles middleware reads them) and
// the public operations of every app. Detached says that the middleware must
// not import internal/service (generateServer). APIKey is nil without
// backend.auth.api_key unless an operation takes keys the project looks up
// itself (OwnKeys, apiKeyFor).
type authData struct {
	Module        string
	SecretEnv     string
	SessionTTL    string
	SessionChecks []string
	RevokeAll     bool
	AccessTTL     string
	RefreshTTL    string
	Mode          string
	Claims        []claimData
	RoleClaims    []string
	PublicOps     []string
	Detached      bool
	APIKey        *apiKeyData
	OwnKeys       bool     // a user package sets apikey.Lookup
	OIDC          bool     // manifest backend.auth.oidc: the servers check its settings
	MFA           *mfaData // nil without two-factor login
}
