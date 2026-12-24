//ff:func feature=manifest type=test control=sequence
//ff:what boolOr — nil이면 기본값, 아니면 가리키는 값
package manifest

import "testing"

func TestBoolOr(t *testing.T) {
	if !boolOr(nil, true) || boolOr(nil, false) {
		t.Error("nil must return the default")
	}
	if boolOr(ptrBool(false), true) || !boolOr(ptrBool(true), false) {
		t.Error("a set value must win over the default")
	}
}
