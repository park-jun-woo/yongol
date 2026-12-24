//ff:func feature=style type=util control=selection
//ff:what darkStrategy — 괄호 둘린 dark 선택자를 공식 두 꼴(.dark 클래스, data-theme 속성)과 견줘 전략을 정한다
package style

import "strings"

// darkStrategy maps a parenthesized dark selector to DarkClass or DarkData,
// ignoring whitespace and attribute quotes; "" when it is neither form.
func darkStrategy(sel string) string {
	norm := strings.NewReplacer(" ", "", `"`, "", "'", "").Replace(sel)
	switch norm {
	case "(&:where(.dark,.dark*))":
		return DarkClass
	case "(&:where([data-theme=dark],[data-theme=dark]*))":
		return DarkData
	default:
		return ""
	}
}
