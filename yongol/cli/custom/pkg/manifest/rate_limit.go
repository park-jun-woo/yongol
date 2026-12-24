//ff:type feature=manifest type=model
//ff:what RateLimit — operationId 하나의 요청 제한
package manifest

// RateLimit is one backend.rate_limit.<operationId> entry.
type RateLimit struct {
	Rate   int    `yaml:"rate"`
	Period string `yaml:"period"` // Go duration
	Key    string `yaml:"key"`    // ip (default)
}
