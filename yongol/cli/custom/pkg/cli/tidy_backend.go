//ff:func feature=cli type=command control=sequence
//ff:what tidyBackend — 생성 백엔드 폴더에서 go mod tidy를 돌린다(GOWORK=off: 백엔드는 자기 모듈). 도구 출력은 stderr로
package cli

import (
	"io"
	"os"
	"os/exec"
)

// goTool is the go command tidyBackend runs; tests replace it.
var goTool = "go"

// tidyBackend runs `go mod tidy` in the generated backend directory dir,
// with GOWORK=off so that a go.work above the artifacts never takes part:
// the backend is a module of its own. The tool's output goes to stderr.
func tidyBackend(dir string, stderr io.Writer) error {
	cmd := exec.Command(goTool, "mod", "tidy")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	cmd.Stdout = stderr
	cmd.Stderr = stderr
	return cmd.Run()
}
