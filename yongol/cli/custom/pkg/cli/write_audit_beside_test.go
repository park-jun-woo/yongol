//ff:func feature=cli type=test control=iteration dimension=1
//ff:what writeAudit — SPECS·ROOT와 나란한 파일은 상대 경로로도 쓰고, 링크/..은 OS가 푸는 실제 폴더에 쓴다
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAuditBeside(t *testing.T) {
	base := writeTree(t, map[string]string{"specs/x": "", "root/x": "", "ext/d/x": ""})
	if err := os.Symlink(filepath.Join(base, "ext", "d"), filepath.Join(base, "root", "link")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(base)
	for out, made := range map[string]string{
		filepath.Join(base, "absolute"): "absolute",
		"relative":                      "relative",
		"./dotted":                      "dotted",
		"specs/../beside":               "beside",
		"root/link/../linked":           "ext/linked",
	} {
		if err := writeAudit("specs", "root", out, []byte("x")); err != nil {
			t.Errorf("%q: %v", out, err)
			continue
		}
		if got, err := os.ReadFile(filepath.Join(base, made)); err != nil || string(got) != "x" {
			t.Errorf("%q: %q %v", out, got, err)
		}
	}
}
