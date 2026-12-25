//ff:type feature=manifest type=model
//ff:what Effective — Manifest에 기본값·상속을 적용한 파생값(결정과 분리)
package manifest

// Effective is derived from a Manifest by Resolve: defaults and inheritance
// applied. It is never parsed and never stored in Manifest. Values that
// depend on backend.auth are zero when auth is absent or its type is tongmun.
type Effective struct {
	Title    string // metadata.title, or metadata.name when empty
	Features string // features catalog path (file or folder), or DefaultFeatures

	Controllers []string // the declared contract kinds in fixed order, one or more; ask Has, Only and Mixed
	Controller  string   // backend.controller of a project with one contract, as written; "" with several
	Lang        string
	Framework   string // "" with several contracts

	AuthMode   string      // backend transport mode ("" without auth)
	Transports []Transport // backend + each declared domain
	SecretEnv  string
	SameSite   string
	CSRF       bool    // CSRF defense on (unset = on)
	Tokens     []Token // access, refresh, and with 2FA on mfa_pending, mfa_setup
	MFA        bool    // 2FA flow on
	MFAClaims  MFAClaims

	CORS          bool // CORS middleware emitted
	Frontend      bool // frontend generated: frontend.enabled is not false (frontendOff); an unwritten enabled is MFV-058, not a silent off
	FrontendStore string
	Metrics       bool
	MetricsPath   string
	Tracing       bool
	HTTPPort      int

	Apps map[string]EffectiveApp // the app blocks the manifest declares, by app name; App resolves any app folder

	cors *CORS // backend.cors as declared, inherited by apps without their own block
}
