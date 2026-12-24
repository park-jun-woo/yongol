//ff:type feature=manifest type=model
//ff:what OIDC — 외부 OpenID Connect 로그인(발급자 주소, 나머지는 값을 담은 환경 변수의 이름)
package manifest

// OIDC is backend.auth.oidc: sign-in with one OpenID Connect provider.
// Issuer is written as it is; every other value is the name of an
// environment variable. An empty AllowedEmailsEnv variable at run time
// refuses every sign-in.
type OIDC struct {
	Issuer           string `yaml:"issuer"`
	ClientIDEnv      string `yaml:"client_id_env"`
	ClientSecretEnv  string `yaml:"client_secret_env"`
	RedirectURLEnv   string `yaml:"redirect_url_env"`
	AllowedEmailsEnv string `yaml:"allowed_emails_env"` // comma-separated emails
}
