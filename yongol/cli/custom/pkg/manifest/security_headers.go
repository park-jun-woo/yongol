//ff:type feature=manifest type=model
//ff:what SecurityHeaders — 브라우저 보안 헤더 설정
package manifest

// SecurityHeaders is backend.security_headers. Enabled nil means enabled.
type SecurityHeaders struct {
	Enabled           *bool               `yaml:"enabled"`
	Profile           string              `yaml:"profile"` // production | dev | api
	HSTS              *HSTS               `yaml:"hsts"`
	CSP               *CSP                `yaml:"csp"`
	XFrameOptions     string              `yaml:"x_frame_options"` // DENY | SAMEORIGIN
	ReferrerPolicy    string              `yaml:"referrer_policy"`
	PermissionsPolicy map[string][]string `yaml:"permissions_policy"`
}
