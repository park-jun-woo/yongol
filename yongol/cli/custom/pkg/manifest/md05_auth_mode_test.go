//ff:func feature=manifest type=test control=sequence
//ff:what md05AuthMode — app의 auth_mode가 cookie/bearer/hybrid와 빈 값 외면 걸린다
package manifest

import "testing"

func TestMd05AuthMode(t *testing.T) {
	expectFindings(t, md05AuthMode(testInput(t, "a:\n  auth_mode: cookie\nb:\n  auth_mode: hybrid\nc: {}\n")))
	expectFindings(t, md05AuthMode(testInput(t, "a:\n  auth_mode: jwt\nb:\n")), "a.auth_mode")
}
