//ff:func feature=manifest type=test control=sequence
//ff:what msh03Profile — production/dev/api와 빈 값은 통과, 다른 값은 profile에서 걸린다
package manifest

import "testing"

func TestMsh03Profile(t *testing.T) {
	expectFindings(t, msh03Profile(testInput(t, "kind: Project\n")))
	expectFindings(t, msh03Profile(testInput(t, "backend:\n  security_headers: {}\n")))
	expectFindings(t, msh03Profile(testInput(t, "backend:\n  security_headers:\n    profile: api\n")))
	expectFindings(t, msh03Profile(testInput(t, "backend:\n  security_headers:\n    profile: staging\n")), "backend.security_headers.profile")
}
