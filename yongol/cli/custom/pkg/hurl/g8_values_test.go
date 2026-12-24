//ff:func feature=hurl type=test-helper control=iteration dimension=1
//ff:what g8Values — Value 목록을 "종류:글@줄:열"을 공백으로 이은 한 줄로(템플릿은 String)
package hurl

import (
	"fmt"
	"strings"
)

// g8Values renders values as "kind:text@line:col" joined by spaces; a
// template value shows its rendered template, others their Text.
func g8Values(vs []Value) string {
	var parts []string
	for _, v := range vs {
		text := v.Text
		if v.Template != nil {
			text = v.Template.String()
		}
		parts = append(parts, fmt.Sprintf("%s:%s@%d:%d", v.Kind, text, v.Line, v.Col))
	}
	return strings.Join(parts, " ")
}
