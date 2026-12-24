//ff:type feature=manifest type=model
//ff:what HTTP — 서버 포트·요청 크기 한도·신뢰 프록시
package manifest

// HTTP is backend.http. Sizes are strings such as "1MiB".
type HTTP struct {
	Port           int                      `yaml:"port"`
	BodyLimit      string                   `yaml:"body_limit"`
	MultipartLimit string                   `yaml:"multipart_limit"`
	HeaderLimit    string                   `yaml:"header_limit"`
	TrustedProxies []string                 `yaml:"trusted_proxies"`
	TLS            *TLS                     `yaml:"tls"`
	Overrides      map[string]*HTTPOverride `yaml:"overrides"` // key = operationId
}
