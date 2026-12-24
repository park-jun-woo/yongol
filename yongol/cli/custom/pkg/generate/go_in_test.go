//ff:func feature=generate type=test-helper control=sequence
//ff:what goIn — 만든 백엔드의 폴더에서 go 명령을 돌리고 실패하면 출력과 함께 시험을 실패로 둔다
package generate

import (
	"os"
	"os/exec"
	"testing"
)

// goIn runs the go command in dir, a folder of a generated backend, with
// env added to the environment.
func goIn(t *testing.T, dir string, env []string, args ...string) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), "GOWORK=off"), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("go %v: %v\n%s", args, err, out)
	}
}
