//ff:func feature=manifest type=test control=sequence
//ff:what mh02Kind — Project는 통과, 다른 값과 빈 값은 kind에서 걸린다
package manifest

import "testing"

func TestMh02Kind(t *testing.T) {
	expectFindings(t, mh02Kind(testInput(t, "kind: Project\n")))
	expectFindings(t, mh02Kind(testInput(t, "kind: Service\n")), "kind")
	expectFindings(t, mh02Kind(testInput(t, "apiVersion: yongol/v1\n")), "kind")
}
