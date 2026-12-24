//ff:func feature=hurl type=test-helper control=selection
//ff:what g7ShowValue — 시험 비교용으로 Value를 "줄:열 종류 내용" 한 줄 글로
package hurl

import (
	"fmt"
)

// g7ShowValue renders v as "line:col kind content": a template as its text
// and part count, a placeholder as {{name}} and the expression position,
// anything else as its Text.
func g7ShowValue(v Value) string {
	switch {
	case v.Template != nil:
		return fmt.Sprintf("%d:%d %s %q/%d", v.Line, v.Col, v.Kind, v.Template.String(), len(v.Template.Parts))
	case v.Placeholder != nil:
		p := v.Placeholder
		return fmt.Sprintf("%d:%d %s {{%s}}@%d:%d fn=%t", v.Line, v.Col, v.Kind, p.Name, p.Line, p.Col, p.Function)
	default:
		return fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Text)
	}
}
