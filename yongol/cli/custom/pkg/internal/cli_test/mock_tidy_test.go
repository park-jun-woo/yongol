//ff:func feature=cli type=test-helper control=sequence
//ff:what mockTidy — 생성물 폴더에서 독립 모듈로 go mod tidy를 실행하는지 확인한다
package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func mockTidy(t *testing.T, fail bool) {
	t.Helper()
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("REAL_GO", realGo)
	tools := t.TempDir()
	script := `#!/bin/sh
set -eu
if [ "$*" != 'mod tidy' ]; then exec "$REAL_GO" "$@"; fi
test "$GOWORK" = off
test -f go.mod
: > tidy.called
`
	if fail {
		script += "echo 'tidy failed' >&2\nexit 3\n"
	}
	if err := os.WriteFile(filepath.Join(tools, "go"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", tools+string(os.PathListSeparator)+os.Getenv("PATH"))
}
