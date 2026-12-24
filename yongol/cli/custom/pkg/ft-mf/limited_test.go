//ff:func feature=ftmf type=test control=sequence
//ff:what FTMFV-001 — 복합에서 HTTP path가 없는 op를 가리키는 키는 걸리고 메시지가 까닭을 말한다. 계약이 하나면 전과 같다
package ftmf

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestLimited(t *testing.T) {
	m, _ := manifest.Parse("manifest.yaml", []byte("backend:\n  rate_limit:\n    Login: {rate: 5, period: 1m}\n    Rebuild: {rate: 1, period: 1m}\n"))
	f, _ := features.Parse("features.yaml", []byte("features:\n  - id: a\n    ops:\n      - {op: Login, path: [POST /login, tool login]}\n      - {op: Rebuild, path: tool rebuild}\n"))
	f.Mode = features.ModeMixed
	got := Check(map[string]*features.Document{"shop": f}, m)
	if len(got) != 1 || got[0].Line != 4 || !strings.Contains(got[0].Message, `"Rebuild" is an op without an HTTP path`) {
		t.Fatalf("mixed: %v", got)
	}
	f.Mode = features.ModeCLI
	if got := Check(map[string]*features.Document{"shop": f}, m); len(got) != 0 {
		t.Errorf("one contract: %v", got)
	}
}
