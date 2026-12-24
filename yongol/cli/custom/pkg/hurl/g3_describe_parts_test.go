//ff:func feature=hurl type=test-helper control=iteration dimension=1
//ff:what g3DescribeParts — 템플릿 조각들을 한 줄로(글은 따옴표, 자리표시자는 {{이름@줄:열}}, 함수는 이름())
package hurl

import (
	"fmt"
	"strconv"
	"strings"
)

// g3DescribeParts renders parts as `["text" {{name@line:col}} {{newDate()@line:col}}]`
// so a test compares texts, placeholder names, kinds and positions as one string.
func g3DescribeParts(parts []TemplatePart) string {
	var out []string
	for _, p := range parts {
		if p.Placeholder == nil {
			out = append(out, strconv.Quote(p.Text))
			continue
		}
		name := p.Placeholder.Name
		if p.Placeholder.Function {
			name += "()"
		}
		out = append(out, fmt.Sprintf("{{%s@%d:%d}}", name, p.Placeholder.Line, p.Placeholder.Col))
	}
	return "[" + strings.Join(out, " ") + "]"
}
