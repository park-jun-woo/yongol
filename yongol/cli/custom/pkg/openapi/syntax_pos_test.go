//ff:func feature=openapi type=test control=sequence
//ff:what syntaxPos — 줄 없는 문구는 줄 0, "line N"은 그 줄, 풀리는 JSON 포인터는 키의 줄·열
package openapi

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSyntaxPos(t *testing.T) {
	src := []byte("a:\n  b:\n    c: x\n")
	if got := syntaxPos("f", src, "boom"); got != (diagnostic.Pos{File: "f"}) {
		t.Errorf("no line: %+v", got)
	}
	if got := syntaxPos("f", src, "yaml: line 2: bad"); got != (diagnostic.Pos{File: "f", Line: 2}) {
		t.Errorf("line: %+v", got)
	}
	if got := syntaxPos("f", src, "construct errors: line 3: cannot construct in /a/b/c"); got != (diagnostic.Pos{File: "f", Line: 3, Col: 5}) {
		t.Errorf("pointer: %+v", got)
	}
	if got := syntaxPos("f", src, "construct errors: line 3: cannot construct in /a/zz"); got != (diagnostic.Pos{File: "f", Line: 3}) {
		t.Errorf("unresolved pointer: %+v", got)
	}
}
