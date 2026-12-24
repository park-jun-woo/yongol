//ff:type feature=manifest type=model
//ff:what ErrorEnvelope — 오류 응답 봉투와 request_id 정책
package manifest

// ErrorEnvelope is backend.error.
type ErrorEnvelope struct {
	RequestID           *RequestID `yaml:"request_id"`
	DefaultLocale       string     `yaml:"default_locale"`
	ExposeInternalError *bool      `yaml:"expose_internal_error"`
}
