//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what isSmoke — 파일 이름이 smoke.hurl이면(폴더·대소문자 무관) 참, 다른 이름은 거짓
package huoa

import "testing"

func TestIsSmoke(t *testing.T) {
	for path, want := range map[string]bool{
		"tests/smoke.hurl":   true,
		"smoke.hurl":         true,
		"tests/Smoke.HURL":   true,
		"tests/smoke2.hurl":  false,
		"tests/a-smoke.hurl": false,
	} {
		if got := isSmoke(path); got != want {
			t.Errorf("%s: %v", path, got)
		}
	}
}
