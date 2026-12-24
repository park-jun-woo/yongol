//ff:func feature=style type=test-helper control=sequence
//ff:what 색 값을 선형 sRGB로 바꾸고 계산할 수 없으면 실패한다
package style

import "testing"

// rcLinear parses an opaque color and fails when it cannot be computed.
func rcLinear(t *testing.T, v string) [3]float64 {
	t.Helper()
	c, ok := parseColor(v)
	if !ok {
		t.Fatalf("parseColor(%q) not ok", v)
	}
	return c
}
