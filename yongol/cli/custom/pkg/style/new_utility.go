//ff:func feature=style type=parser control=sequence
//ff:what newUtility — 유틸리티 원문을 변형·바탕 이름·중요 표시로 나눈다
package style

import "strings"

// newUtility splits one @apply class: "!" before or after marks it
// important (v3 and v4 spellings), colons outside brackets separate the
// variants from the base.
func newUtility(s *Sheet, text string, off int) Utility {
	body := text
	important := strings.HasPrefix(body, "!") || strings.HasSuffix(body, "!")
	body = strings.TrimSuffix(strings.TrimPrefix(body, "!"), "!")
	parts := splitVariants(body)
	return Utility{Text: text, Variants: parts[:len(parts)-1], Base: parts[len(parts)-1], Important: important, Pos: s.pos(off), off: off}
}
