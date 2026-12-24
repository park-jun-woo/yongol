//ff:type feature=manifest type=model
//ff:what RequestID — request_id 미들웨어 설정
package manifest

// RequestID is backend.error.request_id.
type RequestID struct {
	TrustUpstream *bool  `yaml:"trust_upstream"`
	Header        string `yaml:"header"`
}
