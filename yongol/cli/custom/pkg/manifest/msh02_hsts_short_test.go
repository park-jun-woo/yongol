//ff:func feature=manifest type=test control=sequence
//ff:what msh02HSTSShort — 1..15551999초는 걸리고 0(미설정)·180일 이상은 통과한다
package manifest

import "testing"

func TestMsh02HSTSShort(t *testing.T) {
	expectFindings(t, msh02HSTSShort(testInput(t, "kind: Project\n")))
	expectFindings(t, msh02HSTSShort(testInput(t, "backend:\n  security_headers:\n    hsts: {}\n")))
	expectFindings(t, msh02HSTSShort(testInput(t, "backend:\n  security_headers:\n    hsts:\n      max_age: 15552000\n")))
	expectFindings(t, msh02HSTSShort(testInput(t, "backend:\n  security_headers:\n    hsts:\n      max_age: 15551999\n")), "backend.security_headers.hsts.max_age")
	expectFindings(t, msh02HSTSShort(testInput(t, "backend:\n  security_headers:\n    hsts:\n      max_age: 1\n")), "backend.security_headers.hsts.max_age")
	expectFindings(t, msh02HSTSShort(testInput(t, "backend:\n  security_headers:\n    profile: dev\n")))
}
