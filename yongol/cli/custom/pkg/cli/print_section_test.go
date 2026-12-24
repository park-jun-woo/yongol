//ff:func feature=cli type=test control=sequence
//ff:what printSection — 빈 본문은 아무것도, 본문은 제목과 두 칸 들여쓴 줄(빈 줄 끝 공백 없음)
package cli

import (
	"bytes"
	"testing"
)

func TestPrintSection(t *testing.T) {
	var b bytes.Buffer
	printSection(&b, "Fix", "\n")
	printSection(&b, "Fix", "a\n\nb\n")
	if b.String() != "\nFix:\n  a\n\n  b\n" {
		t.Errorf("got %q", b.String())
	}
}
