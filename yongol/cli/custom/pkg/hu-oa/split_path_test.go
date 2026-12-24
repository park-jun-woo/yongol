//ff:func feature=huoa type=test control=sequence
//ff:what splitPath — "/"로 나누고 빈 segment는 뺀다
package huoa

import "testing"

func TestSplitPath(t *testing.T) {
	if got := sprint(splitPath("/a//{{b}}/c/")); got != "[a {{b}} c]" {
		t.Fatalf("%s", got)
	}
	if got := splitPath("/"); len(got) != 0 {
		t.Fatalf("root: %v", got)
	}
}
