//ff:type feature=manifest type=model
//ff:what Auth — 인증 결정(jwt 또는 tongmun, 서명 키 환경 변수, 사용자 테이블, 클레임, 토큰 수명, 전송 방식, 2FA, API 키). 역할 어휘는 features roles
package manifest

// Auth is backend.auth.
type Auth struct {
	Type      string `yaml:"type"`       // jwt | tongmun; tongmun takes no other key
	SecretEnv string `yaml:"secret_env"` // env var holding the signing key
	// Secret is a literal signing key. It is never valid; it is accepted by
	// the parser only so that MFV-008 can reject it with a targeted message.
	Secret    string           `yaml:"secret"`
	UserTable string           `yaml:"user_table"`
	Claims    map[string]Claim `yaml:"claims"` // UserClaim field name → claim; the role vocabulary of Role/Roles is features roles

	SessionTTL           string   `yaml:"session_ttl"`
	SessionChecks        []string `yaml:"session_checks"`
	AccessTokenTTL       string   `yaml:"access_token_ttl"`  // Go duration
	RefreshTokenTTL      string   `yaml:"refresh_token_ttl"` // Go duration
	DetectReuseLogoutAll *bool    `yaml:"detect_reuse_logout_all"`

	Mode   string  `yaml:"mode"` // cookie | bearer | hybrid
	Cookie *Cookie `yaml:"cookie"`
	CSRF   *CSRF   `yaml:"csrf"`
	MFA    *MFA    `yaml:"mfa"`
	APIKey *APIKey `yaml:"api_key"`
	OIDC   *OIDC   `yaml:"oidc"`
}
