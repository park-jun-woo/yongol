//ff:func feature=manifest type=test control=sequence
//ff:what oneOf — 허용 목록에 있는 값만 참
package manifest

import "testing"

func TestOneOf(t *testing.T) {
	if !oneOf("b", "a", "b") || oneOf("c", "a", "b") || oneOf("a") {
		t.Error("oneOf must test membership")
	}
}
