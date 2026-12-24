//ff:type feature=manifest type=model
//ff:what CSRF — 이중 제출 쿠키 CSRF 방어 설정
package manifest

// CSRF is backend.auth.csrf. Enabled nil means enabled.
type CSRF struct {
	Enabled     *bool    `yaml:"enabled"`
	CookieName  string   `yaml:"cookie_name"`
	HeaderName  string   `yaml:"header_name"`
	ExemptPaths []string `yaml:"exempt_paths"`
	MaxAge      int      `yaml:"max_age"` // seconds
}
