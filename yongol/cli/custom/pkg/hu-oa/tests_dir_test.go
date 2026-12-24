//ff:func feature=huoa type=test control=sequence
//ff:what testsDir — 가장 얕은 파일의 폴더, 깊이가 같으면 앞의 것, 없으면 빈 글자
package huoa

import "testing"

func TestTestsDir(t *testing.T) {
	if got := testsDir([]string{"specs/a/tests/x/b.hurl", "specs/a/tests/a.hurl", "specs/a/tests/c.hurl"}); got != "specs/a/tests" {
		t.Fatalf("got %q", got)
	}
	if got := testsDir([]string{"t/x/a.hurl", "t/y/b.hurl"}); got != "t/x" {
		t.Fatalf("equal depth: %q", got)
	}
	if got := testsDir(nil); got != "" {
		t.Fatalf("none: %q", got)
	}
}
