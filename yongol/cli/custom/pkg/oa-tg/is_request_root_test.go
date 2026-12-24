//ff:func feature=oatg type=test control=sequence
//ff:what isRequestRoot — request·query만 참
package oatg

import "testing"

func TestIsRequestRoot(t *testing.T) {
	if !isRequestRoot("request") || !isRequestRoot("query") || isRequestRoot("client") || isRequestRoot("current-claim") {
		t.Fatal("roots")
	}
}
