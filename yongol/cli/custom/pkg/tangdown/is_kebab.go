//ff:func feature=tangdown type=util control=sequence
//ff:what isKebab — 이름이 소문자 kebab-case인가(맥락 키, do 인자·출력 이름)
package tangdown

import "regexp"

var kebabRe = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// isKebab reports whether s is lower kebab-case: lower ASCII letters and
// digits in words joined by single hyphens, starting with a letter
// (current-claim, org-id, user-agent).
func isKebab(s string) bool {
	return kebabRe.MatchString(s)
}
