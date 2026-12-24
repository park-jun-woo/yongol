//ff:func feature=cli type=test-helper control=iteration dimension=1
//ff:what trioPostgres — 임시 폴더에 유닉스 소켓만 여는 PostgreSQL을 새로 띄워 sql을 돌리고 그 주소를 돌려준다. 설치되어 있지 않으면 건너뛴다
package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func trioPostgres(t *testing.T, sql string) string {
	t.Helper()
	found, _ := filepath.Glob("/usr/lib/postgresql/*/bin/initdb")
	if len(found) == 0 || os.Getuid() == 0 {
		t.Skip("no PostgreSQL to start")
	}
	bin := filepath.Dir(found[len(found)-1])
	dir, err := os.MkdirTemp("", "pg") // short: a socket path holds 107 bytes
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	data := filepath.Join(dir, "data")
	for _, step := range [][]string{
		{"initdb", "-D", data, "-U", "trio", "-A", "trust", "--no-sync"},
		{"pg_ctl", "-D", data, "-w", "-l", filepath.Join(dir, "log"), "-o", "-k " + dir + " -c listen_addresses='' -c fsync=off", "start"},
		{"psql", "-h", dir, "-U", "trio", "-d", "postgres", "-v", "ON_ERROR_STOP=1", "-c", sql},
	} {
		if out, err := exec.Command(filepath.Join(bin, step[0]), step[1:]...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", step[0], err, out)
		}
		if step[0] == "initdb" {
			t.Cleanup(func() { exec.Command(filepath.Join(bin, "pg_ctl"), "-D", data, "-m", "immediate", "stop").Run() })
		}
	}
	return "postgres://trio@/postgres?host=" + dir
}
