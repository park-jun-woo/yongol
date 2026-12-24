//ff:func feature=cli type=test control=iteration dimension=1
//ff:what runExplain — 코드 하나(대소문자 무관)는 설명 0, 인자 수가 틀리거나 모르는 코드(codes.yaml에 없는 tangdown TG 코드 포함)는 2
package cli_test

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunExplain(t *testing.T) {
	for _, c := range []struct {
		args        []string
		code        int
		out, errOut string
	}{
		{[]string{"pgp-002"}, exitOK, "PGP-002 [check] ddl", ""},
		{[]string{"ygv-023"}, exitOK, "YGV-023 [check] tangdown", ""},
		{[]string{"TGV-030"}, exitUsage, "", `YGC-003 [check]: yongl explain: unknown code "TGV-030"`},
		{nil, exitUsage, "", "YGC-002 [check]: yongl explain: want one CODE"},
		{[]string{"A", "B"}, exitUsage, "", "want one CODE"},
		{[]string{"XXP-001"}, exitUsage, "", `yongl:0:0: YGC-003 [check]: yongl explain: unknown code "XXP-001"`},
		{[]string{"ygc-002"}, exitOK, "YGC-002 [check] yongl\n", ""},
		{[]string{"tsv-011"}, exitOK, "TSV-011 [check] ts\n", ""},
	} {
		var stdout, stderr bytes.Buffer
		code := run(t, append([]string{"explain"}, c.args...), &stdout, &stderr)
		if code != c.code || !strings.Contains(stdout.String(), c.out) || !strings.Contains(stderr.String(), c.errOut) {
			t.Errorf("%v: %d\nstdout %s\nstderr %s", c.args, code, stdout.String(), stderr.String())
		}
	}
}
