//ff:func feature=hurl type=util control=sequence
//ff:what isFeatureFile — 이름이 .feature(Gherkin)로 끝나는지(대소문자 무시)
package hurl

import "strings"

// isFeatureFile reports whether name has the Gherkin .feature extension,
// in any case.
func isFeatureFile(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".feature")
}
