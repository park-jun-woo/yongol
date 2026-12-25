//ff:func feature=manifest type=helper control=iteration dimension=1
//ff:what mdApplicationIDProblem — mobile.application_id의 문제를 설명한다(없으면 빈 문자열): 점으로 나눈 두 부분 이상, 부분마다 소문자로 시작하는 a-z0-9, Java·Kotlin·Swift 예약어 금지
package manifest

import (
	"regexp"
	"strings"
)

// applicationIDPattern is a reverse domain name of two or more parts, each
// a lower-case ASCII letter followed by letters and digits.
var applicationIDPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(\.[a-z][a-z0-9]*)+$`)

// mdApplicationIDProblem describes what is wrong with an application_id, or
// "" if it is fine. Its parts become package names of the generated code,
// so a reserved word of Java, Kotlin or Swift is rejected.
func mdApplicationIDProblem(id string) string {
	if id == "" {
		return "is missing"
	}
	if !applicationIDPattern.MatchString(id) {
		return quote(id) + " is not a reverse domain name (two or more parts joined by dots, each a lower-case letter followed by a-z and 0-9)"
	}
	for _, part := range strings.Split(id, ".") {
		if mobileReservedWords[part] {
			return quote(id) + " has the part " + quote(part) + ", a reserved word of Java, Kotlin or Swift"
		}
	}
	return ""
}
