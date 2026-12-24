//ff:func feature=openapi type=test control=sequence
//ff:what firstOf — 빈 목록은 "", 아니면 첫 값
package openapi

import "testing"

func TestFirstOf(t *testing.T) {
	if firstOf(nil) != "" || firstOf([]string{"a", "b"}) != "a" {
		t.Error("firstOf")
	}
}
