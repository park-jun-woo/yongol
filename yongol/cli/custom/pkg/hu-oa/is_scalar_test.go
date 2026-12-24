//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what isScalar — 타입이 있고 객체·배열을 허용하지 않을 때만 참
package huoa

import "testing"

func TestIsScalar(t *testing.T) {
	for src, want := range map[string]bool{
		`{"type": "string"}`:            true,
		`{"type": ["integer", "null"]}`: true,
		`{"type": "object"}`:            false,
		`{"type": ["array", "null"]}`:   false,
		`{}`:                            false,
	} {
		if got := isScalar(schemaOf(t, src)); got != want {
			t.Errorf("%s: %v", src, got)
		}
	}
}
