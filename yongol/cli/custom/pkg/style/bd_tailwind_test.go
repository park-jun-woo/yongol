//ff:func feature=style type=test-helper control=sequence
//ff:what bdTailwind — 환경변수 YONGOL_TAILWIND_CLI의 실제 Tailwind CLI(없으면 시험을 건너뜀)
package style

import (
	"os"
	"testing"
	"time"
)

// bdTailwind returns the real Tailwind CLI named by YONGOL_TAILWIND_CLI
// and skips the test when the variable is not set.
func bdTailwind(t *testing.T) Tailwind {
	t.Helper()
	cli := os.Getenv("YONGOL_TAILWIND_CLI")
	if cli == "" {
		t.Skip("YONGOL_TAILWIND_CLI not set: real Tailwind CLI test skipped")
	}
	return Tailwind{CLI: cli, Timeout: 2 * time.Minute}
}
