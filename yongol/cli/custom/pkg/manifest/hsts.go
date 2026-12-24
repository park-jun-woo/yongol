//ff:type feature=manifest type=model
//ff:what HSTS — Strict-Transport-Security 설정
package manifest

// HSTS is backend.security_headers.hsts. MaxAge is in seconds.
type HSTS struct {
	MaxAge            int   `yaml:"max_age"`
	IncludeSubDomains *bool `yaml:"include_subdomains"`
	Preload           *bool `yaml:"preload"`
}
