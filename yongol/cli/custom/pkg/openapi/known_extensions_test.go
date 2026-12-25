//ff:func feature=openapi type=test control=sequence
//ff:what knownExtensions — x-yongol-token-type은 Operation에, x-yongol-observe는 문서 최상위(T)에 붙는다
package openapi

import "testing"

func TestKnownExtensions(t *testing.T) {
	k := knownExtensions()
	if len(k) != 2 || k["x-yongol-token-type"] != "Operation" || k["x-yongol-observe"] != "T" {
		t.Errorf("got %v", k)
	}
}
