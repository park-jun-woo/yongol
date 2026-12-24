//ff:func feature=cli type=test control=iteration dimension=1
//ff:what runCheckAll — 바른 specs는 0(텍스트·JSON), check 진단이 있으면 1, PATH 수가 틀리면 YGC-002로 2
package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunCheckAll(t *testing.T) {
	good := writeTree(t, goodSpecs)
	bad := writeTree(t, specsWith(map[string]string{"shop/features.yaml": ""}))
	for _, c := range []struct {
		json        bool
		paths       []string
		code        int
		out, errOut string
	}{
		{false, []string{good}, exitOK, "check 0,", ""},
		{true, []string{good}, exitOK, "[", ""},
		{false, []string{bad}, exitCheck, "FTP-001", ""},
		{false, nil, exitUsage, "", "want one PATH"},
		{false, []string{good, good}, exitUsage, "", "got 2"},
	} {
		var stdout, stderr bytes.Buffer
		args := []string{"check"}
		if c.json {
			args = append(args, "--json")
		}
		code := run(t, append(args, c.paths...), &stdout, &stderr)
		if c.json && !json.Valid(stdout.Bytes()) || code != c.code || !strings.Contains(stdout.String(), c.out) || !strings.Contains(stderr.String(), c.errOut) {
			t.Errorf("%v: %d\nstdout %s\nstderr %s", c.paths, code, stdout.String(), stderr.String())
		}
	}
}
