//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestRunInit — OpenCLI 시작 명세가 검사를 통과하고 재초기화해도 사용자 편집을 보존한다
package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunInit(t *testing.T) {
	root := filepath.Join(t.TempDir(), "demo-cli")
	specs := filepath.Join(root, "yongol")
	for _, args := range [][]string{{"init", root}, {"check", specs}} {
		var out, stderr bytes.Buffer
		if code := run(t, args, &out, &stderr); code != exitOK {
			t.Fatalf("%v: %d %s %s", args, code, out.String(), stderr.String())
		}
	}
	file := filepath.Join(specs, "cli", "services", "app", "Run.md")
	if err := os.WriteFile(file, []byte("edited"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want int
	}{
		{[]string{"init", root}, exitCheck},
		{[]string{"init", root, root}, exitUsage},
		{[]string{"init", filepath.Join(root, "bad name")}, exitUsage},
	} {
		var out, stderr bytes.Buffer
		if code := run(t, tc.args, &out, &stderr); code != tc.want {
			t.Errorf("%v: %d %s", tc.args, code, stderr.String())
		}
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "edited" {
		t.Fatalf("changed %s: %q %v", file, data, err)
	}
}
