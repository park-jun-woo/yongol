//ff:func feature=features type=test-helper control=iteration dimension=1
//ff:what expectFindings — 발견의 키 경로가 기대와 순서까지 같은지 본다
package features

import "testing"

// expectFindings asserts that the findings are exactly at the key paths
// want, in order.
func expectFindings(t *testing.T, got []finding, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d findings %+v, want paths %v", len(got), got, want)
	}
	for i, f := range got {
		if f.Path != want[i] {
			t.Errorf("finding %d at %q, want %q (%s)", i, f.Path, want[i], f.Message)
		}
	}
}
