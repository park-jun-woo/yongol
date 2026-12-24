//ff:func feature=cli type=test control=sequence
//ff:what hasServices — services 폴더 있음은 nil, 없음은 stat 오류 원문을 Basis에 둔 YGP-002, 파일이면 Basis 없는 YGP-002
package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestHasServices(t *testing.T) {
	if diags := hasServices(writeTree(t, map[string]string{"services/a.md": ""})); diags != nil {
		t.Error(diags)
	}
	missing := t.TempDir()
	_, err := os.Stat(filepath.Join(missing, "services"))
	want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: missing}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: tangdown.CodeLayout,
		Message: missing + " has no services/ directory (give services/, the app folder holding it, or the specs directory)", Basis: []string{err.Error()}}
	if diags := hasServices(missing); len(diags) != 1 || !diagnostic.Equal(diags[0], want) {
		t.Errorf("missing: %+v, want %+v", diags, want)
	}
	file := writeTree(t, map[string]string{"services": ""})
	if diags := hasServices(file); len(diags) != 1 || diags[0].Code != tangdown.CodeLayout || diags[0].Basis != nil {
		t.Errorf("file: %+v", diags)
	}
}
