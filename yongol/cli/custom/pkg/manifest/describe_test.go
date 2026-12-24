//ff:func feature=manifest type=test control=sequence
//ff:what describe — 빈 경로는 "the document", 나머지는 경로 그대로
package manifest

import "testing"

func TestDescribe(t *testing.T) {
	if got := describe(""); got != "the document" {
		t.Errorf("root: %q", got)
	}
	if got := describe("backend.http"); got != "backend.http" {
		t.Errorf("path: %q", got)
	}
}
