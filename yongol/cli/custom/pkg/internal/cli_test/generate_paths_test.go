//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestGeneratePaths — 경로 수 및 입력 자신 또는 입력 상위 경로 검사
package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratePaths(t *testing.T) {
	tree := map[string]string{}
	for path, s := range specsWith(map[string]string{"dbs/main/models/user/users.sql": ""}) {
		tree[filepath.Join("input", path)] = s
	}
	root := writeTree(t, tree)
	src := filepath.Join(root, "input")
	for _, c := range []struct {
		args    []string
		code    int
		message string
	}{
		{[]string{"gen"}, exitUsage, "YGC-002"},
		{[]string{"gen", src}, exitUsage, "YGC-002"},
		{[]string{"gen", src, src}, exitCheck, "is the specs directory"},
		{[]string{"gen", src, root}, exitCheck, "or contains it"},
	} {
		var stdout, stderr bytes.Buffer
		code := run(t, c.args, &stdout, &stderr)
		if code != c.code || !strings.Contains(stderr.String(), c.message) {
			t.Errorf("%v: %d %s %s", c.args, code, stdout.String(), stderr.String())
		}
		if _, err := os.Stat(filepath.Join(src, "manifest.yaml")); err != nil {
			t.Fatal(err)
		}
	}
}
