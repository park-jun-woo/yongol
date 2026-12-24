//ff:func feature=tgmo type=test control=sequence
//ff:what describeKeys — 키가 있으면 정렬해 나열, 없으면 값 하나·목록
package tgmo

import "testing"

func TestDescribeKeys(t *testing.T) {
	if got := describeKeys(map[string]bool{"b": true, "a": true}); got != "result keys: a, b" {
		t.Errorf("keys: %s", got)
	}
	if got := describeKeys(nil); got != "the result is a single value or a list, with no keys" {
		t.Errorf("none: %s", got)
	}
}
