//ff:func feature=manifest type=accessor control=sequence
//ff:what rule.level — 규칙 수준(코드 글자 V는 check, L은 lint)
package manifest

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// level is the rule's level, read from the letter of its code (MFV check,
// MFL lint). The table therefore cannot disagree with the code.
func (r rule) level() diagnostic.Level {
	l, _ := diagnostic.CodeLevel(string(r.ID))
	return l
}
