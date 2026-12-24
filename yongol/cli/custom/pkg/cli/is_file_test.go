//ff:func feature=cli type=test control=sequence
//ff:what isFile — 일반 파일만 참, 폴더·없는 이름은 거짓
package cli

import "testing"

func TestIsFile(t *testing.T) {
	dir := writeTree(t, map[string]string{"a.yaml": "", "d/x": ""})
	if !isFile(dir, "a.yaml") || isFile(dir, "d") || isFile(dir, "missing") {
		t.Error("isFile")
	}
}
