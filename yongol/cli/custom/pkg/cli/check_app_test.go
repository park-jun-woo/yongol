//ff:func feature=cli type=test control=sequence
//ff:what checkApp — 바른 app은 check 0, 깨진 features는 FTV, 그 app 범위에 FT check 진단이 있으면 features 검사를 건너뛴다
package cli

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckApp(t *testing.T) {
	good := yongol.ParseAll(writeTree(t, goodSpecs))
	if got := checkApp(good, "shop", good.ParseDiagnostics, ""); !diagnostic.Generable(got) {
		t.Fatalf("good: %v", got)
	}
	twice := strings.Replace(goodFeatures, "features:\n", "features:\n  - {id: health, name: B, desc: d, ops: [{op: B, path: GET /b, desc: d}]}\n", 1)
	bad := yongol.ParseAll(writeTree(t, specsWith(map[string]string{"shop/features.yaml": twice})))
	if got := checkApp(bad, "shop", bad.ParseDiagnostics, ""); firstCheck(got) == "" {
		t.Errorf("duplicate feature: want FTV, got %v", got)
	}
	gate := append(bad.ParseDiagnostics, diagnostic.Diagnostic{Level: diagnostic.LevelCheck, Code: features.CodeSyntax})
	if got := checkApp(bad, "shop", gate, ""); strings.Contains(codesText(got), "FTV") {
		t.Errorf("FT broken in scope: features skipped, got %v", got)
	}
}
