//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what statusUntested — 5xx 아닌 세 자리 상태만 참, 범위·default·5xx는 거짓
package huoa

import "testing"

func TestStatusUntested(t *testing.T) {
	if statusUntested("200", nil) || statusUntested("200", map[string]bool{"200": true}) {
		t.Fatal("uncalled or covered response")
	}
	for key, want := range map[string]bool{"200": true, "404": true, "500": false, "4XX": false, "default": false, "20": false} {
		if got := statusUntested(key, map[string]bool{}); got != want {
			t.Errorf("%s: %v", key, got)
		}
	}
}
