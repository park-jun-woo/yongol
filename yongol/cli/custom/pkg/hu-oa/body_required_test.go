//ff:func feature=huoa type=test control=sequence
//ff:what bodyRequired — 요청 본문이 required: true인 operation만 참
package huoa

import "testing"

func TestBodyRequired(t *testing.T) {
	ops := testOps(t)
	if !bodyRequired(ops[1].Op) || bodyRequired(ops[0].Op) {
		t.Fatal("required body")
	}
}
