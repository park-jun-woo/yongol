//ff:func feature=generate type=test control=iteration dimension=1
//ff:what 생성한 internal/async를 임시 모듈로 빌드하고 실제 WebSocket 접속으로 시험한다(testdata/async의 runtime_test.go.txt·relay_test.go.txt·limits_test.go.txt, 경합 검사 포함)
package generate

import (
	"os"
	"os/exec"
	"testing"
)

func TestGenerateAsyncRun(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a module")
	}
	dir := asyncModule(t)
	for _, args := range [][]string{{"vet", "-mod=mod", "./..."}, {"test", "-mod=mod", "-race", "-count=1", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
	}
}
