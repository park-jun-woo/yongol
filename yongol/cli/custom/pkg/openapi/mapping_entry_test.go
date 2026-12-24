//ff:func feature=openapi type=test control=sequence
//ff:what mappingEntry — 이름이 맞는 (키, 값) 노드, 없으면 (nil, nil)
package openapi

import "testing"

func TestMappingEntry(t *testing.T) {
	m := yamlRoot([]byte("a: 1\nb: 2\n"))
	if k, v := mappingEntry(m, "b"); k == nil || k.Line != 2 || v.Value != "2" {
		t.Errorf("found: %v %v", k, v)
	}
	if k, v := mappingEntry(m, "c"); k != nil || v != nil {
		t.Error("missing key must give nil")
	}
}
