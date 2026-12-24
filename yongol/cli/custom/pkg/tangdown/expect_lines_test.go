//ff:func feature=tangdown type=test-helper control=iteration dimension=1
//ff:what expectLines — 탐지 결과의 줄 목록이 기대와 같은지 본다
package tangdown

import "testing"

// expectLines fails the test unless got reports exactly the given lines,
// in order.
func expectLines(t *testing.T, got []finding, lines ...int) {
	t.Helper()
	if len(got) != len(lines) {
		t.Fatalf("got %d findings %+v, want lines %v", len(got), got, lines)
	}
	for i, f := range got {
		if f.At.Line != lines[i] {
			t.Errorf("finding %d at line %d, want %d (%s)", i, f.At.Line, lines[i], f.Message)
		}
		if f.Message == "" {
			t.Errorf("finding %d has no message", i)
		}
	}
}
