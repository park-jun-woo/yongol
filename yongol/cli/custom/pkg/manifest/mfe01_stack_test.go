//ff:func feature=manifest type=test control=sequence
//ff:what mfe01Stack — typescript/react/vite 또는 빈 값 외에는 각각 걸린다
package manifest

import "testing"

func TestMfe01Stack(t *testing.T) {
	expectFindings(t, mfe01Stack(testInput(t, "kind: Project\n")))
	expectFindings(t, mfe01Stack(testInput(t, "frontend:\n  lang: typescript\n  framework: react\n  bundler: vite\n")))
	expectFindings(t, mfe01Stack(testInput(t, "frontend: {}\n")))
	expectFindings(t, mfe01Stack(testInput(t, "frontend:\n  lang: js\n  framework: vue\n  bundler: webpack\n")), "frontend.lang", "frontend.framework", "frontend.bundler")
}
