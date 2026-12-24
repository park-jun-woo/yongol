//ff:func feature=manifest type=test control=sequence
//ff:what md10AppName — 공용 폴더 이름의 블록과, kebab이 아니거나 manifest 루트 키인 app 폴더가 걸린다
package manifest

import (
	"path/filepath"
	"testing"
)

func TestMd10AppName(t *testing.T) {
	expectFindings(t, md10AppName(testInput(t, "admin: {}\nback-office: {}\n")))
	expectFindings(t, md10AppName(testInput(t, "internal: {}\n")), "internal")
	dir := t.TempDir()
	for _, p := range []string{"admin/api/openapi.yaml", "Shop/services/a.md", "backend/frontend/a.html", "my_app/style.css"} {
		writeTestFile(t, filepath.Join(dir, filepath.FromSlash(p)), nil)
	}
	in := testInput(t, "admin: {}\n")
	in.dir = dir
	expectFindings(t, md10AppName(in), "", "", "")
}
