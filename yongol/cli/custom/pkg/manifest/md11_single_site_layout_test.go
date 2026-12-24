//ff:func feature=manifest type=test control=sequence
//ff:what md11SingleSiteLayout — specs 루트에 바로 있는 api/·services/·frontend/·style.css·tests/가 걸리고 app 폴더·공용 항목은 통과
package manifest

import (
	"path/filepath"
	"testing"
)

func TestMd11SingleSiteLayout(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"admin/api/openapi.yaml", "admin/features.yaml", "dbs/main/a.sql", "internal/x/x.go"} {
		writeTestFile(t, filepath.Join(dir, filepath.FromSlash(p)), nil)
	}
	in := testInput(t, "kind: Project\n")
	expectFindings(t, md11SingleSiteLayout(in))
	in.dir = dir
	expectFindings(t, md11SingleSiteLayout(in))
	writeTestFile(t, filepath.Join(dir, "api", "openapi.yaml"), nil)
	writeTestFile(t, filepath.Join(dir, "style.css"), nil)
	writeTestFile(t, filepath.Join(dir, "features.yaml"), nil)
	expectFindings(t, md11SingleSiteLayout(in), "", "", "")
}
