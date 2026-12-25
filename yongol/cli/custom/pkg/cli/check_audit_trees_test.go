//ff:func feature=cli type=test control=iteration dimension=1
//ff:what checkAuditTrees — 나란한 ROOT는 받고, SPECS 자신·상위·내부와 그리로 가는 링크는 거부한다. exportAudit는 파일을 읽기 전에 거부한다
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestCheckAuditTrees(t *testing.T) {
	base := writeTree(t, map[string]string{"work/specs/d/x": "", "work/root/x": "", "work/specs2/x": ""})
	work := filepath.Join(base, "work")
	specs, link := filepath.Join(work, "specs"), filepath.Join(base, "link")
	if err := os.Symlink(filepath.Join(specs, "d"), link); err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{filepath.Join(work, "root"), filepath.Join(work, "specs2")} {
		if err := checkAuditTrees(specs, root); err != nil {
			t.Errorf("%s: %v", root, err)
		}
	}
	out := filepath.Join(t.TempDir(), "audit.json")
	for _, root := range []string{specs, work, base, filepath.Join(specs, "d"), link, link + "/.."} {
		// Hashing base or link would fail on the link with another message.
		err := exportAudit(&yongol.Fullstack{SpecsDir: specs}, []string{specs, root}, out)
		if err == nil || !strings.Contains(err.Error(), "overlaps the specs directory") {
			t.Errorf("%s: %v", root, err)
		}
	}
	if _, err := os.Lstat(out); !os.IsNotExist(err) {
		t.Errorf("out exists: %v", err)
	}
}
