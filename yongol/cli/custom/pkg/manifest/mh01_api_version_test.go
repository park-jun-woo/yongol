//ff:func feature=manifest type=test control=sequence
//ff:what mh01APIVersion — yongol/v1은 통과, 다른 값과 빈 값은 apiVersion에서 걸린다
package manifest

import "testing"

func TestMh01APIVersion(t *testing.T) {
	expectFindings(t, mh01APIVersion(testInput(t, "apiVersion: yongol/v1\n")))
	expectFindings(t, mh01APIVersion(testInput(t, "apiVersion: yongol/v2\n")), "apiVersion")
	expectFindings(t, mh01APIVersion(testInput(t, "kind: Project\n")), "apiVersion")
}
