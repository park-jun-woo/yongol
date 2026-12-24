//ff:func feature=huoa type=test control=sequence
//ff:what smokeCalled — smoke.hurl 요청의 operation만 모으고 다른 파일·짝 없는 요청은 뺀다
package huoa

import "testing"

func TestSmokeCalled(t *testing.T) {
	ops := testOps(t)
	got := smokeCalled([]call{{File: "tests/smoke.hurl", Op: &ops[0]}, {File: "tests/a.hurl", Op: &ops[1]}, {File: "tests/smoke.hurl"}})
	if len(got) != 1 || !got[&ops[0]] {
		t.Fatalf("%v", got)
	}
}
