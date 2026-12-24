//ff:func feature=manifest type=test control=sequence
//ff:what msh01CSPPermissive — default-src의 *와 'unsafe-eval'은 값마다 걸리고 다른 값은 통과한다
package manifest

import "testing"

func TestMsh01CSPPermissive(t *testing.T) {
	expectFindings(t, msh01CSPPermissive(testInput(t, "kind: Project\n")))
	expectFindings(t, msh01CSPPermissive(testInput(t, "backend:\n  security_headers:\n    profile: api\n")))
	expectFindings(t, msh01CSPPermissive(testInput(t, "backend:\n  security_headers:\n    csp:\n      directives:\n        default-src: [\"'self'\"]\n        script-src: ['*']\n")))
	p := "backend.security_headers.csp.directives.default-src"
	bad := "backend:\n  security_headers:\n    csp:\n      directives:\n        default-src: ['*', \"'self'\", \"'unsafe-eval'\"]\n"
	expectFindings(t, msh01CSPPermissive(testInput(t, bad)), p, p)
}
