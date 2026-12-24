//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestRunGenerate — 진단과 생성 판정을 구분하고 거부 시 기존 산출물을 보존한다
package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunGenerate(t *testing.T) {
	clean := specsWith(map[string]string{"dbs/main/models/user/users.sql": ""})
	good := writeTree(t, clean)
	clean["dbs/logs/logs.sql"] = "CREATE TABLE logs (\n id bigint PRIMARY KEY\n);\n"
	twoDBs := writeTree(t, clean)
	delete(clean, "dbs/logs/logs.sql")
	clean["shop/features.yaml"] = strings.Replace(goodFeatures, "features:", "tables:\n  users:\n    name: 사용자\nfeatures:", 1)
	lintOnly := writeTree(t, clean)
	delete(clean, "shop/features.yaml")
	bad := writeTree(t, clean)
	for _, c := range []struct {
		name        string
		src         string
		code        int
		out, errOut string
	}{
		{"valid", good, exitOK, "check 0, lint 0", ""},
		{"missing", bad, exitCheck, "FTP-001", "generate refused"},
		{"lint", lintOnly, exitCheck, "check 0, lint 1", "generate refused: 0 check and 1 lint"},
		{"dbs", twoDBs, exitCheck, "PGV-006", "generate refused: 1 check and 0 lint"},
		{"tidy", good, exitCheck, "check 0, lint 0", "tidy failed"},
	} {
		t.Run(c.name, func(t *testing.T) {
			mockTidy(t, c.name == "tidy")
			arts := writeTree(t, map[string]string{"backend/stale.txt": "original", "backend/go.mod": "module old"})
			var stdout, stderr bytes.Buffer
			code := run(t, []string{"gen", c.src, arts}, &stdout, &stderr)
			if code != c.code || !strings.Contains(stdout.String(), c.out) || !strings.Contains(stderr.String(), c.errOut) {
				t.Fatalf("exit %d\nstdout %s\nstderr %s", code, stdout.String(), stderr.String())
			}
			old, err := os.ReadFile(filepath.Join(arts, "backend/stale.txt"))
			if c.src != good {
				if err != nil || string(old) != "original" {
					t.Errorf("generation refused but output changed: %s %v", old, err)
				}
				return
			}
			if !os.IsNotExist(err) {
				t.Errorf("stale artifacts: %v", err)
			}
			if _, err := os.Stat(filepath.Join(arts, "backend", "go.mod")); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(arts, "backend", "tidy.called")); err != nil {
				t.Fatal(err)
			}
		})
	}
}
