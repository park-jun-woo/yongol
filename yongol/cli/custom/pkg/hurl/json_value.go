//ff:type feature=hurl type=model
//ff:what JSONValue — 본문 JSON 값(객체 멤버·배열 원소는 원문 순서)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// JSONValue is one value of a JSON body. Members and Elements keep source
// order (duplicate keys are kept, as Hurl keeps them).
//
//	null, bool, number  Text (as written)
//	string              String
//	placeholder         Placeholder
//	array               Elements
//	object              Members
type JSONValue struct {
	diagnostic.Pos
	Kind        JSONKind
	Text        string
	String      *Template
	Placeholder *Placeholder
	Elements    []JSONValue
	Members     []JSONMember
}
