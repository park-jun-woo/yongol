//ff:func feature=openapi type=test control=sequence
//ff:what observeValues — method 일곱, kind 둘, auth 셋
package openapi

import "testing"

func TestObserveValues(t *testing.T) {
	v := observeValues()
	if len(v) != 3 || len(v["method"]) != 7 || len(v["kind"]) != 2 || len(v["auth"]) != 3 {
		t.Errorf("got %v", v)
	}
}
