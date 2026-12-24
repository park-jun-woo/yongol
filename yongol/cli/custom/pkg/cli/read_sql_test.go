//ff:func feature=cli type=test control=sequence
//ff:what readSQL — 읽으면 parse 결과, 못 읽으면 주어진 코드의 check·parse 진단 하나(OS 오류 원문)
package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestReadSQL(t *testing.T) {
	dir := writeTree(t, map[string]string{"a.sql": "x"})
	parse := func(p string, src []byte) []diagnostic.Diagnostic {
		return []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: p}, Message: string(src)}}
	}
	if got := readSQL(filepath.Join(dir, "a.sql"), "MOP-001", parse); len(got) != 1 || got[0].Message != "x" {
		t.Errorf("read: %v", got)
	}
	_, err := os.ReadFile(dir)
	want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: dir}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: "MOP-001", Message: err.Error()}
	if got := readSQL(dir, "MOP-001", parse); len(got) != 1 || !diagnostic.Equal(got[0], want) {
		t.Errorf("unreadable: %v, want %v", got, want)
	}
}
