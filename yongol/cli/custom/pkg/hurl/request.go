//ff:type feature=hurl type=model
//ff:what Request — 메서드, URL 템플릿, 헤더, 요청 구역, 본문
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Request is the request part of an entry. Pos is the method token.
// Sections keep source order and spelling; Hurl allows each request
// section name once.
type Request struct {
	diagnostic.Pos
	Method   string // as written: [A-Z]+, not restricted to the known verbs
	URL      Template
	Headers  []KeyValue
	Sections []Section
	Body     *Value // nil when there is no body
}
