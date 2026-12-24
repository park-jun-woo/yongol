//ff:type feature=hurl type=model
//ff:what Response — HTTP 버전, 상태 코드, 헤더, 응답 구역(Captures/Asserts), 본문
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Response is the expected response of an entry. Pos is the version token.
// StatusAny marks "HTTP *"; Status is then 0. Sections keep source order;
// Hurl allows [Captures] and [Asserts] more than once.
type Response struct {
	diagnostic.Pos
	Version   string // "HTTP", "HTTP/1.0", "HTTP/1.1", "HTTP/2", "HTTP/3" or "HTTP/*"
	Status    int
	StatusAny bool
	Headers   []KeyValue
	Sections  []Section
	Body      *Value // nil when there is no body
}
