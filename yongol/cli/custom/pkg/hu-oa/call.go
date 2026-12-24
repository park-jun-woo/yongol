//ff:type feature=huoa type=model
//ff:what call — {{host}}로 보내는 Hurl 요청 하나와 경로 맞춤 결과(맞은 경로의 operation, 메서드까지 맞은 operation)
package huoa

import "github.com/park-jun-woo/yongol/pkg/hurl"

// call is one request a .hurl file sends to {{host}}, with the result of
// matching its path once (matchCall). Path is the URL after {{host}} up
// to "?" or "#", placeholders written {{name}}. Route is an operation of
// the best matching route (any method), nil when no route matches; Op is
// the operation of that route for the request's method, nil when the
// route has none.
type call struct {
	File  string
	Entry hurl.Entry
	Path  string
	Route *operation
	Op    *operation
}
