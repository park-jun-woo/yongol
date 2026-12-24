//ff:func feature=manifest type=util control=sequence
//ff:what envName — 환경 변수 이름 꼴([A-Za-z_][A-Za-z0-9_]*)인지
package manifest

import "regexp"

var reEnvName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// envName reports whether s is a valid environment variable name.
func envName(s string) bool {
	return reEnvName.MatchString(s)
}
