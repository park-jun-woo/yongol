//ff:type feature=manifest type=model
//ff:what MFA — 2단계 인증(TOTP) 정책
package manifest

// MFA is backend.auth.mfa. Its presence turns two-factor login on unless
// Enabled is false. Durations are Go duration strings.
type MFA struct {
	Enabled               *bool    `yaml:"enabled"`
	Issuer                string   `yaml:"issuer"`
	RequiredRoles         []string `yaml:"required_roles"` // role ids; signed = every signed-in user
	EncryptKeyEnv         string   `yaml:"encrypt_key_env"`
	EncryptKeyPreviousEnv string   `yaml:"encrypt_key_previous_env"`
	PendingTTL            string   `yaml:"pending_ttl"` // lifetime of the mfa_pending token
	SetupTTL              string   `yaml:"setup_ttl"`   // lifetime of the mfa_setup token
	MaxAttempts           int      `yaml:"max_attempts"`
	Lockout               string   `yaml:"lockout"`
	BackupCodes           int      `yaml:"backup_codes"`
	IssueRefresh          *bool    `yaml:"issue_refresh"`
	UserIDClaim           string   `yaml:"user_id_claim"`
	RoleClaim             string   `yaml:"role_claim"`
	AccountClaim          string   `yaml:"account_claim"`
}
