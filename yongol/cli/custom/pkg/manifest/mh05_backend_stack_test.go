//ff:func feature=manifest type=test control=sequence
//ff:what mh05BackendStack — 기본·go+gin은 통과, 다른 조합은 lang 또는 framework에서 걸린다
package manifest

import "testing"

func TestMh05BackendStack(t *testing.T) {
	expectFindings(t, mh05BackendStack(testInput(t, "kind: Project\n")))
	expectFindings(t, mh05BackendStack(testInput(t, "backend:\n  lang: go\n  framework: gin\n")))
	expectFindings(t, mh05BackendStack(testInput(t, "backend:\n  lang: python\n")), "backend.lang")
	expectFindings(t, mh05BackendStack(testInput(t, "backend:\n  framework: echo\n")), "backend.framework")
}
