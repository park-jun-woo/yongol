//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what hasBody — 본문·[Form]·[Multipart]가 있으면 참, [Query]만 있으면 거짓
package huoa

import "testing"

func TestHasBody(t *testing.T) {
	for src, want := range map[string]bool{
		"POST {{host}}/a\n{}\n":                      true,
		"POST {{host}}/a\n[Form]\nx: 1\n":            true,
		"POST {{host}}/a\n[Multipart]\nx: 1\n":       true,
		"POST {{host}}/a\n[Query]\nx: 1\n":           false,
		"POST {{host}}/a\nAuthorization: Bearer x\n": false,
	} {
		if got := hasBody(testRequest(t, src).Request); got != want {
			t.Errorf("%q: %v", src, got)
		}
	}
}
