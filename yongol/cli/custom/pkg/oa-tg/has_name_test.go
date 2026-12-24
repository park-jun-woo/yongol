//ff:func feature=oatg type=test control=sequence
//ff:what hasName — 맞춤 꼴(fold)로 같은 이름이 있으면 참
package oatg

import "testing"

func TestHasName(t *testing.T) {
	names := []string{"body_text", "X-Request-Id"}
	if !hasName(names, "body-text") || !hasName(names, "x-request-id") || hasName(names, "body") || hasName(nil, "a") {
		t.Fatal("names")
	}
}
