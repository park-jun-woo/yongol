//ff:func feature=tangdown type=test control=sequence
//ff:what Document.pos — 경로·줄과 그 줄 첫 비공백 열로 위치를 만든다
package tangdown

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDocumentPos(t *testing.T) {
	d := &Document{Path: "p.md", Source: []byte("a\n  - b\n")}
	if got := d.pos(2); got != (diagnostic.Pos{File: "p.md", Line: 2, Col: 3}) {
		t.Errorf("pos(2) = %+v", got)
	}
	if got := d.pos(0); got != (diagnostic.Pos{File: "p.md"}) {
		t.Errorf("pos(0) = %+v", got)
	}
}
