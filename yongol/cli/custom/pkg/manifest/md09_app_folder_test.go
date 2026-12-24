//ff:func feature=manifest type=test control=sequence
//ff:what md09AppFolder — app 폴더가 없거나 app 항목이 없는 블록만 걸리고, specs 폴더를 모르면 보지 않는다
package manifest

import (
	"path/filepath"
	"testing"
)

func TestMd09AppFolder(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "admin", "api", "openapi.yaml"), nil)
	writeTestFile(t, filepath.Join(dir, "empty", "notes.md"), nil)
	src := "admin: {route_prefix: /admin}\nempty: {}\nshop:\n"
	expectFindings(t, md09AppFolder(testInput(t, src)))
	in := testInput(t, src)
	in.dir = dir
	expectFindings(t, md09AppFolder(in), "empty", "shop")
}
