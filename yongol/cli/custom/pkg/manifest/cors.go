//ff:type feature=manifest type=model
//ff:what CORS — 교차 출처 정책(백엔드 전역 또는 app별)
package manifest

// CORS is backend.cors or <app>.cors. The generator emits the
// CORS middleware only when backend.cors.enabled is true.
type CORS struct {
	Enabled          *bool    `yaml:"enabled"`
	AllowOrigins     []string `yaml:"allow_origins"`
	AllowMethods     []string `yaml:"allow_methods"`
	AllowHeaders     []string `yaml:"allow_headers"`
	ExposeHeaders    []string `yaml:"expose_headers"`
	AllowCredentials bool     `yaml:"allow_credentials"`
	MaxAge           string   `yaml:"max_age"` // Go duration (legacy: time.Duration, so an integer was read as nanoseconds)
}
