//ff:func feature=cli type=test control=iteration dimension=1
//ff:what runCheck — PATH 수가 틀리면 YGC-002(2), 없는 PATH(SSOT 읽기 코드)·맞지 않는 PATH(YGP-002)와 check 진단은 1, 텍스트·JSON 출력
package cli_test

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCheck(t *testing.T) {
	dir := writeTree(t, map[string]string{"a.hurl": goodHurl, "bad.hurl": "GET\n", "x.md": "# x\n"})
	for _, c := range []struct {
		ssot        string
		json        bool
		paths       []string
		code        int
		out, errOut string
	}{
		{"hurl", false, nil, exitUsage, "", "yongl:0:0: YGC-002 [check]: yongl hurl check: want one PATH, got 0 (yongl hurl help)\n"},
		{"hurl", false, []string{dir, dir}, exitUsage, "", "YGC-002 [check]: yongl hurl check: want one PATH, got 2"},
		{"hurl", true, []string{filepath.Join(dir, "none")}, exitCheck, `"code": "HUP-001"`, ""},
		{"hurl", false, []string{filepath.Join(dir, "none")}, exitCheck, "none:0:0: HUP-001 [check]: stat " + filepath.Join(dir, "none") + ": no such file", ""},
		{"tangdown", false, []string{filepath.Join(dir, "x.md")}, exitCheck, "YGP-002 [check]: " + filepath.Join(dir, "x.md") + " is not under a services/", ""},
		{"hurl", false, []string{filepath.Join(dir, "a.hurl")}, exitOK, "check 0, lint 0\n", ""},
		{"hurl", true, []string{filepath.Join(dir, "a.hurl")}, exitOK, "[]\n", ""},
		{"hurl", false, []string{dir}, exitCheck, "HUP-002 [check]", ""},
	} {
		var stdout, stderr bytes.Buffer
		args := []string{c.ssot, "check"}
		if c.json {
			args = append(args, "--json")
		}
		code := run(t, append(args, c.paths...), &stdout, &stderr)
		if c.json && !json.Valid(stdout.Bytes()) || code != c.code || !strings.Contains(stdout.String(), c.out) || !strings.Contains(stderr.String(), c.errOut) {
			t.Errorf("%s %v: %d\nstdout %s\nstderr %s", c.ssot, c.paths, code, stdout.String(), stderr.String())
		}
	}
}
