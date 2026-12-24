//ff:func feature=manifest type=test control=sequence
//ff:what mh11LogoRequired — 프런트엔드가 켜졌는데 로고가 없으면 metadata.logo에서 걸리고, 로고가 있거나 enabled: false면 통과
package manifest

import "testing"

func TestMh11LogoRequired(t *testing.T) {
	expectFindings(t, mh11LogoRequired(testInput(t, "kind: Project\n")), "metadata.logo")
	expectFindings(t, mh11LogoRequired(testInput(t, "frontend:\n  enabled: true\n")), "metadata.logo")
	expectFindings(t, mh11LogoRequired(testInput(t, "metadata:\n  logo: brand/logo.png\nfrontend:\n  enabled: true\n")))
	expectFindings(t, mh11LogoRequired(testInput(t, "frontend:\n  enabled: false\n")))
}
