//ff:func feature=manifest type=test control=sequence
//ff:what ms01CSRFOffCookie — csrf.enabled: false 명시만 걸린다
package manifest

import "testing"

func TestMs01CSRFOffCookie(t *testing.T) {
	expectFindings(t, ms01CSRFOffCookie(testInput(t, "backend:\n  auth:\n    csrf:\n      enabled: false\n")), "backend.auth.csrf.enabled")
	expectFindings(t, ms01CSRFOffCookie(testInput(t, "backend:\n  auth:\n    csrf:\n      enabled: true\n")))
	expectFindings(t, ms01CSRFOffCookie(testInput(t, "backend:\n  auth:\n    csrf:\n      cookie_name: c\n")))
	expectFindings(t, ms01CSRFOffCookie(testInput(t, "backend:\n  auth:\n    type: jwt\n")))
	expectFindings(t, ms01CSRFOffCookie(testInput(t, "kind: Project\n")))
}
