//ff:func feature=cli type=test-helper control=sequence
//ff:what hostStep — go.work에 의존하지 않고 생성 모듈에서 빌드하거나 다음 세대를 생성한다
package cli_test

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

func hostStep(t *testing.T, dir, tool string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, tool, args...)
	c.Dir = dir
	c.Env = append(os.Environ(), "GOWORK=off", "YONGOL_TAILWIND_CLI=")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", tool, args, err, out)
	}
}
