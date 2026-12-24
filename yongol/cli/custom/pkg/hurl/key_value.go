//ff:type feature=hurl type=model
//ff:what KeyValue — "key: value" 한 줄(헤더, 쿼리·폼·쿠키·BasicAuth 항목)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// KeyValue is one "key: value" line: a header or a query, form, cookie or
// basic-auth parameter. Pos is the start of the key.
type KeyValue struct {
	diagnostic.Pos
	Key   Template
	Value Template
}
