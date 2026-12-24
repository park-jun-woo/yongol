//ff:func feature=hurl type=test-helper control=iteration dimension=1
//ff:what g4DescribeJSON — JSON 값을 "종류:글@줄:열" 한 줄로(배열 원소·객체 멤버는 재귀, 키는 "키"@줄:열=값)
package hurl

import (
	"fmt"
	"strconv"
	"strings"
)

// g4DescribeJSON renders v as "kind:text@line:col" so a test compares one
// string: strings are quoted, placeholders are {{name}}, array elements and
// object members ("key"@line:col=value) are rendered recursively.
func g4DescribeJSON(v JSONValue) string {
	s := v.Text
	if v.String != nil {
		s = strconv.Quote(v.String.String())
	}
	if v.Placeholder != nil {
		s = "{{" + v.Placeholder.Name + "}}"
	}
	var parts []string
	for _, e := range v.Elements {
		parts = append(parts, g4DescribeJSON(e))
	}
	for _, m := range v.Members {
		parts = append(parts, fmt.Sprintf("%q@%d:%d=%s", m.Key.String(), m.Line, m.Col, g4DescribeJSON(m.Value)))
	}
	if v.Kind == JSONArray {
		s = "[" + strings.Join(parts, ",") + "]"
	}
	if v.Kind == JSONObject {
		s = "{" + strings.Join(parts, ",") + "}"
	}
	return fmt.Sprintf("%s:%s@%d:%d", v.Kind, s, v.Line, v.Col)
}
