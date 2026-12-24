//ff:func feature=cli type=test control=iteration dimension=1
//ff:what run — cobra 트리 전체: 개요·help·-h, explain, check, SSOT 하위 명령, 모르는 이름 YGC-001, 잘못된 선택 사항·인자는 pflag·cobra 원문을 담은 YGC-002로 2
package cli_test

import (
	"bytes"
	"strings"
	"testing"
)

func TestCommands(t *testing.T) {
	dir := writeTree(t, map[string]string{"a.hurl": goodHurl})
	for _, c := range []struct {
		args        []string
		code        int
		out, errOut string
	}{
		{nil, exitOK, "SSOT:", ""},
		{[]string{"help"}, exitOK, "yongl explain <CODE>", ""},
		{[]string{"help", "hurl"}, exitOK, "SSOT:", ""},
		{[]string{"--help"}, exitOK, "SSOT:", ""},
		{[]string{"-h"}, exitOK, "SSOT:", ""},
		{[]string{"explain", "FTP-002"}, exitOK, "FTP-002 [check] features", ""},
		{[]string{"features", "codes"}, exitOK, "FTP-001", ""},
		{[]string{"check"}, exitUsage, "", "YGC-002"},
		{[]string{"check", "--nope", dir}, exitUsage, "", "yongl:0:0: YGC-002 [check]: yongl check: unknown flag: --nope (yongl help)\n"},
		{[]string{"nope"}, exitUsage, "", `yongl:0:0: YGC-001 [check]: unknown SSOT or command "nope"`},
		{[]string{"-help"}, exitUsage, "", "YGC-002 [check]: yongl: unknown shorthand flag: 'e' in -elp (yongl help)"},
		{[]string{"hurl"}, exitOK, "yongl hurl check", ""},
		{[]string{"hurl", "help"}, exitOK, "문법은 yongl hurl grammar", ""},
		{[]string{"hurl", "-h"}, exitOK, "PATH:", ""},
		{[]string{"hurl", "check", "-h"}, exitOK, "PATH:", ""},
		{[]string{"hurl", "grammar"}, exitOK, "# Hurl 시험 문법서", ""},
		{[]string{"hurl", "codes"}, exitOK, "HUP-002", ""},
		{[]string{"hurl", "check", dir}, exitOK, "check 0, lint 0", ""},
		{[]string{"hurl", "check", dir, "--json"}, exitOK, "[]", ""},
		{[]string{"hurl", "check", "--bogus", dir}, exitUsage, "", "yongl:0:0: YGC-002 [check]: yongl hurl check: unknown flag: --bogus (yongl hurl help)\n"},
		{[]string{"hurl", "check", "--tailwind", "x", dir}, exitUsage, "", "unknown flag: --tailwind (yongl hurl help)"},
		{[]string{"hurl", "codes", "x"}, exitUsage, "", "YGC-002 [check]: yongl hurl codes: unexpected arguments"},
		{[]string{"hurl", "lint"}, exitUsage, "", `YGC-001 [check]: yongl hurl: unknown command "lint"`},
		{[]string{"__complete"}, exitUsage, "", "YGC-002 [check]: yongl __complete: requires at least 1 arg(s), only received 0\n"},
	} {
		var stdout, stderr bytes.Buffer
		code := run(t, c.args, &stdout, &stderr)
		if code != c.code || !strings.Contains(stdout.String(), c.out) || !strings.Contains(stderr.String(), c.errOut) {
			t.Errorf("%v: %d\nstdout %.200s\nstderr %s", c.args, code, stdout.String(), stderr.String())
		}
	}
}
