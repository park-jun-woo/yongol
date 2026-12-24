//ff:func feature=external type=test control=iteration dimension=1
//ff:what Generate 오류 시험 — 검증 실패, 패키지 이름 없음, operation 없음이면 아무것도 쓰지 않는다
package external

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateErrors checks that Generate writes nothing when the document
// is invalid, the folder gives no package name or no operation is left.
func TestGenerateErrors(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(dir, name)
		_ = os.WriteFile(p, []byte(text), 0o644)
		return p
	}
	invalid := write("invalid.yaml", "openapi: 3.0.3\ninfo: {title: T}\npaths: {}\n")
	empty := write("empty.yaml", "openapi: 3.0.3\ninfo: {title: T, version: '1'}\npaths: {/a: {get: {responses: {'200': {description: ok}}}}}\n")
	cases := []struct{ source, out, want string }{
		{invalid, "x", "validate OpenAPI"},
		{"testdata/escrow.openapi.yaml", "2x", "gives no Go package name"},
		{empty, "x", "no operation to generate"},
	}
	for _, c := range cases {
		out := filepath.Join(dir, "out", c.out)
		if _, err := Generate(c.source, out); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Generate(%s, %s) = %v, want %q", c.source, c.out, err, c.want)
		}
		if _, err := os.Stat(out); err == nil {
			t.Errorf("%s was written", out)
		}
	}
}
