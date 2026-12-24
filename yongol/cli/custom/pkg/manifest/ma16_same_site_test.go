//ff:func feature=manifest type=test control=sequence
//ff:what ma16SameSite — Lax/Strict/None 외(대소문자 구분)는 걸린다
package manifest

import "testing"

func TestMa16SameSite(t *testing.T) {
	expectFindings(t, ma16SameSite(testInput(t, "backend:\n  auth:\n    cookie:\n      same_site: Lax\n")))
	expectFindings(t, ma16SameSite(testInput(t, "backend:\n  auth:\n    cookie:\n      same_site: Strict\n")))
	expectFindings(t, ma16SameSite(testInput(t, "backend:\n  auth:\n    cookie:\n      same_site: None\n")))
	expectFindings(t, ma16SameSite(testInput(t, "backend:\n  auth:\n    cookie:\n      same_site: lax\n")), "backend.auth.cookie.same_site")
	expectFindings(t, ma16SameSite(testInput(t, "backend:\n  auth:\n    cookie:\n      access_name: a\n")))
	expectFindings(t, ma16SameSite(testInput(t, "backend:\n  auth:\n    type: jwt\n")))
	expectFindings(t, ma16SameSite(testInput(t, "kind: Project\n")))
}
