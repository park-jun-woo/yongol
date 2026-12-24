//ff:func feature=orchestrator type=test control=sequence
//ff:what parseServices 시험 — backend.tangdown가 없으면 아무것도 읽지 않고(nil), 있으면 그 언어로 읽는다
package yongol

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestParseServices(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "services"), 0o755)
	os.WriteFile(filepath.Join(dir, "services", "x.md"), []byte("not tangdown\n"), 0o644)
	if set, diags := parseServices(dir, &manifest.Manifest{}); set != nil || diags != nil {
		t.Errorf("no backend.tangdown: %v %v", set, diags)
	}
	m := &manifest.Manifest{}
	m.Backend.Tangdown = "ko"
	if set, diags := parseServices(dir, m); set == nil || len(diags) == 0 {
		t.Errorf("ko: %v %v", set, diags)
	}
}

func TestServiceBoundary(t *testing.T) {
	root := writeTree(t, map[string]string{
		"yongol/cli/services/a/b/Run.md":                   "## tangdown:Subject",
		"yongol/web/services/Home.md":                      "## tangdown:주제",
		"yongol/cli/misc/Other.md":                         "## tangdown:Subject",
		"pkg/app/Rules.md":                                 "## tangdown:주제",
		"yongol/cli/custom/pkg/a/testdata/services/Run.md": "## tangdown:주제",
		"yongol/cli/custom/pkg/a/Stray.md":                 "## tangdown:주제",
		"yongol/cli/testdata/Case.md":                      "## tangdown:주제",
		"pkg/app/README.md":                                "```markdown\n## tangdown:Subject\n```",
	})
	ds := misplacedTangdown(filepath.Join(root, "yongol"))
	var got []string
	for _, d := range ds {
		got = append(got, string(d.Code)+" "+filepath.Base(d.Pos.File))
	}
	if !slices.Equal(got, []string{"YGP-002 Stray.md", "YGP-002 Other.md", "YGP-002 Case.md", "YGP-002 Rules.md"}) {
		t.Fatal(got)
	}
}
