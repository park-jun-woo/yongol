//ff:type feature=hurl type=model
//ff:what Query — 응답에서 값을 꺼내는 쿼리(종류와 인자)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Query selects a value from the response. Type is the query keyword:
// status, url, header, cookie, body, xpath, jsonpath, regex, variable,
// duration, bytes, sha256, md5 or certificate. Args holds its arguments in
// source order: header/xpath/jsonpath/variable take one string, regex one
// string or regex, certificate one string (the attribute name), cookie the
// cookie name and, when present, the attribute as a second string.
type Query struct {
	diagnostic.Pos
	Type string
	Args []Value
}
