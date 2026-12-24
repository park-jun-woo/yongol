//ff:func feature=openapi type=test control=sequence
//ff:what pointerKey — 뿌리 없음·없는 단계는 nil, 맵 키·시퀀스 항목·~1 이스케이프를 따른다
package openapi

import "testing"

func TestPointerKey(t *testing.T) {
	if pointerKey(nil, "/a") != nil {
		t.Error("nil root must give nil")
	}
	root := yamlRoot([]byte("paths:\n  /a/b:\n    tags: [x, y]\n"))
	if k := pointerKey(root, "/paths/~1a~1b/tags/1"); k == nil || k.Value != "y" || k.Line != 3 || k.Column != 15 {
		t.Errorf("escaped path: %+v", k)
	}
	if k := pointerKey(root, "/paths/~1a~1b"); k == nil || k.Line != 2 || k.Column != 3 {
		t.Errorf("key: %+v", k)
	}
	if pointerKey(root, "/nope/deeper") != nil {
		t.Error("missing step must give nil")
	}
}
