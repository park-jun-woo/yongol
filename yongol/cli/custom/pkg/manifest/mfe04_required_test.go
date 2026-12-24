//ff:func feature=manifest type=test control=sequence
//ff:what mfe04Required — enabled: true면 빈 lang·framework가 각각 걸리고, enabled가 false이거나 없으면 보지 않는다
package manifest

import "testing"

func TestMfe04Required(t *testing.T) {
	expectFindings(t, mfe04Required(testInput(t, "kind: Project\n")))
	expectFindings(t, mfe04Required(testInput(t, "frontend: {}\n")))
	expectFindings(t, mfe04Required(testInput(t, "frontend:\n  enabled: false\n")))
	expectFindings(t, mfe04Required(testInput(t, "frontend:\n  enabled: true\n  lang: typescript\n  framework: react\n")))
	expectFindings(t, mfe04Required(testInput(t, "frontend:\n  enabled: true\n")), "frontend.lang", "frontend.framework")
	expectFindings(t, mfe04Required(testInput(t, "frontend:\n  enabled: true\n  lang: typescript\n")), "frontend.framework")
}
