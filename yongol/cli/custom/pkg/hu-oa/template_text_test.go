//ff:func feature=huoa type=test control=sequence
//ff:what templateText — 자리표시자가 없으면 글자와 참, 있으면 거짓
package huoa

import "testing"

func TestTemplateText(t *testing.T) {
	url := testRequest(t, "GET {{host}}/a\n").Request.URL
	if _, ok := templateText(url); ok {
		t.Fatal("placeholder")
	}
	url = testRequest(t, "GET http://x/a\n").Request.URL
	if s, ok := templateText(url); !ok || s != "http://x/a" {
		t.Fatalf("%q %v", s, ok)
	}
}
