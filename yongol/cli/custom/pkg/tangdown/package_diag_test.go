//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what packageDiag — TGP와 yongol이 못 파싱한 문서의 진단은 빼고, 나머지는 문서 원문으로 열을 채워(모르는 경로는 열 0) 옮긴다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPackageDiag(t *testing.T) {
	parsed := &Document{Path: "services/a/Op.md", Source: []byte("x\n  - y\n"), AST: bindDoc(KindFlow, "Op").AST}
	docs := map[string]*Document{parsed.Path: parsed, "services/a/En.md": {Path: "services/a/En.md"}}
	cases := []struct {
		name string
		x    diagnostic.Diagnostic
		keep bool
		col  int
	}{
		{"parse", diag.Errorf("TGP-020", parsed.Path, 2, "old subject"), false, 0},
		{"unparsed document", diag.Warnf("TGL-005", "services/a/En.md", 0, "package"), false, 0},
		{"parsed document", diag.Errorf("TGV-030", parsed.Path, 2, "dup"), true, 3},
		{"directory", diag.Errorf("TGV-032", "services/a", 0, "cannot read"), true, 0},
	}
	for _, c := range cases {
		got, ok := packageDiag(c.x, docs)
		if ok != c.keep || ok && (got.Code != c.x.Code || got.File != c.x.File || got.Col != c.col || got.Phase != diagnostic.PhaseValidate || got.Message != c.x.Message) {
			t.Errorf("%s: %+v, %v", c.name, got, ok)
		}
	}
}
