//ff:func feature=tgmo type=util control=sequence
//ff:what squash — 생성 convert.Fit이 이름을 맞추는 꼴(소문자, -·_ 뺌)
package tgmo

import "strings"

// squash returns name as the generated convert.Fit compares a do input
// with a Params field: lower case with '-' and '_' removed.
func squash(name string) string {
	return strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(name))
}
