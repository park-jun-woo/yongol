//ff:func feature=hurl type=util control=sequence
//ff:what joinComma — 이름들을 ", "로 잇는다
package hurl

import "strings"

// joinComma joins names with ", ".
func joinComma(names []string) string {
	return strings.Join(names, ", ")
}
