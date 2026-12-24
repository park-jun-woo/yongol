//ff:type feature=hurl type=model
//ff:what Entry — 요청 하나와 선택적인 응답 명세
package hurl

// Entry is one request and the response it expects. Response is nil when
// the entry declares no response (no HTTP line).
type Entry struct {
	Request  Request
	Response *Response
}
