//ff:func feature=features type=test control=sequence
//ff:what posRef — 같은 파일이면 "line N", 다른 파일이면 "파일:N"
package features

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPosRef(t *testing.T) {
	if got := posRef(diagnostic.Pos{File: "a.yaml", Line: 4}, diagnostic.Pos{File: "a.yaml", Line: 9}); got != "line 4" {
		t.Errorf("same file: %q", got)
	}
	if got := posRef(diagnostic.Pos{File: "f/a.yaml", Line: 4}, diagnostic.Pos{File: "f/b.yaml", Line: 2}); got != "f/a.yaml:4" {
		t.Errorf("other file: %q", got)
	}
}
