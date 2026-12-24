//ff:func feature=manifest type=test control=sequence
//ff:what mfeStack — 빈 값·지원 값은 통과, 다른 값은 frontend.<key>에서 걸린다
package manifest

import "testing"

func TestMfeStack(t *testing.T) {
	expectFindings(t, mfeStack("framework", "", "react"))
	expectFindings(t, mfeStack("framework", "react", "react"))
	expectFindings(t, mfeStack("framework", "vue", "react"), "frontend.framework")
}
