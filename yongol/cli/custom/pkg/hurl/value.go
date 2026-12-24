//ff:type feature=hurl type=model
//ff:what Value — 술어 값·필터 인자·옵션 값·본문을 한 꼴로(종류별로 쓰는 필드가 다름)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Value is a literal, template or body. Which fields are set depends on
// Kind:
//
//	null, bool, integer, float  Text (as written: "null", "true", "-12", "1.50")
//	regex                       Text (the pattern, "\/" read as "/")
//	hex, base64                 Text (the encoded text between "," and ";")
//	xml                         Text (the XML document)
//	duration                    Text (as written: "500ms", "3")
//	string                      Template
//	file                        Template (the file name)
//	placeholder                 Placeholder
//	multiline                   Template (content), Lang, Attributes, Variables (graphql)
//	json                        JSON
type Value struct {
	diagnostic.Pos
	Kind        ValueKind
	Text        string
	Template    *Template
	Placeholder *Placeholder
	JSON        *JSONValue
	Lang        string   // multiline: "", "json", "xml" or "graphql"
	Attributes  []string // multiline: "escape", "novariable"
	Variables   *JSONValue
}
