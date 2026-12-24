//ff:func feature=manifest type=test-helper control=sequence
//ff:what expectPos — 키 경로에 적힌 위치가 기대한 줄·열인지 본다
package manifest

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// expectPos asserts that path was recorded at line:col of manifest.yaml.
func expectPos(t *testing.T, src *Source, path string, line, col int) {
	t.Helper()
	got, ok := src.Positions[path]
	if !ok {
		t.Fatalf("path %q not recorded", path)
	}
	if got != (diagnostic.Pos{File: src.File, Line: line, Col: col}) {
		t.Errorf("path %q at %d:%d, want %d:%d", path, got.Line, got.Col, line, col)
	}
}
