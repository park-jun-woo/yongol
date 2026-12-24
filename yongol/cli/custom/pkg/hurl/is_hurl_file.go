//ff:func feature=hurl type=util control=sequence
//ff:what isHurlFile — 이름이 .hurl로 끝나는지(대소문자 무시)
package hurl

import "strings"

// isHurlFile reports whether name has the .hurl extension, in any case.
func isHurlFile(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".hurl")
}
