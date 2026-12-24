//ff:func feature=manifest type=test-helper control=iteration dimension=1
//ff:what expectFindings — 발견의 키 경로 목록이 기대와 같은지 본다
package manifest

import "testing"

// expectFindings asserts that found has exactly the key paths want, in order.
func expectFindings(t *testing.T, found []Finding, want ...string) {
	t.Helper()
	if len(found) != len(want) {
		t.Fatalf("got %d findings %v, want paths %v", len(found), found, want)
	}
	for i, f := range found {
		if f.Path != want[i] {
			t.Errorf("finding %d: path %q, want %q (%s)", i, f.Path, want[i], f.Message)
		}
	}
}
