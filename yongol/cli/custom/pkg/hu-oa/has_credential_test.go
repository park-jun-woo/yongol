//ff:func feature=huoa type=test control=sequence
//ff:what hasCredential — Authorization·Cookie 헤더나 [Cookies] 구역이면 참, 다른 헤더만 있으면 거짓
package huoa

import "testing"

func TestHasCredential(t *testing.T) {
	for src, want := range map[string]bool{
		"GET {{host}}/me\nAuthorization: Bearer {{token}}\n": true,
		"GET {{host}}/me\nCookie: access={{token}}\n":        true,
		"GET {{host}}/me\n[Cookies]\naccess: {{token}}\n":    true,
		"GET {{host}}/me\nAccept: application/json\n":        false,
	} {
		if got := hasCredential(testRequest(t, src).Request); got != want {
			t.Errorf("%q: got %v", src, got)
		}
	}
}
