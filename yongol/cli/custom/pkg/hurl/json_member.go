//ff:type feature=hurl type=model
//ff:what JSONMember — JSON 객체 멤버 하나(키 템플릿과 값)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// JSONMember is one "key": value pair of a JSON object. Pos is the key.
type JSONMember struct {
	diagnostic.Pos
	Key   Template
	Value JSONValue
}
