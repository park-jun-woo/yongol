//ff:func feature=tangdown type=test-helper control=iteration dimension=1
//ff:what grammarSurface — 문법서의 mark 블록을 services 배치대로 써서 locale로 ParseDir·Check하고 파싱 진단·check 진단이 있으면 시험을 실패시킨다
package tangdown

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// grammarSurface writes the GRAMMAR.md blocks marked mark under a new specs
// folder, parses them in locale and checks them: no block, a parse
// diagnostic or a check-level diagnostic fails t.
func grammarSurface(t *testing.T, mark, locale string) {
	t.Helper()
	blocks := grammarBlocks(t, Grammar, mark)
	if len(blocks) == 0 {
		t.Fatalf("GRAMMAR.md has no %s block", mark)
	}
	specs := t.TempDir()
	for path, body := range blocks {
		infraWrite(t, filepath.Join(specs, filepath.FromSlash(path)), body)
	}
	set, diags := ParseDir(specs, locale)
	if len(set.Docs) != len(blocks) || len(diags) != 0 {
		t.Fatalf("%s: %d docs of %d blocks, parse diags %v", mark, len(set.Docs), len(blocks), diags)
	}
	for _, d := range Check(set) {
		if d.Level == diagnostic.LevelCheck {
			t.Errorf("%s: check diag %v", mark, d)
		}
	}
}
