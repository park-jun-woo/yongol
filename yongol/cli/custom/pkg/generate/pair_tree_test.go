//ff:func feature=generate type=test-helper control=sequence
//ff:what pairTree — specs 폴더를 locale로 읽어 generateFlows로 생성하고 생성 파일(상대 경로 → 내용)과 업무 함수 자리를 돌려준다
package generate

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// pairTree parses the specs folder dir in locale, generates its TANGDOWN
// packages into a new backend folder and returns the generated files and
// the flows. Any parse diagnostic or generation error fails t.
func pairTree(t *testing.T, dir, locale string) (map[string]string, map[string]flowRef) {
	t.Helper()
	specs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	set, diags := tangdown.ParseDir(specs, locale)
	if len(diags) != 0 {
		t.Fatalf("%s (%s): %v", dir, locale, diags)
	}
	backend := t.TempDir()
	tx := func(*ast.Document, ast.Endpoint) bool { return true }
	flows, _, err := generateFlows(set, filepath.Join(specs, "services"), backend, "m", "app", tx)
	if err != nil {
		t.Fatalf("%s (%s): %v", dir, locale, err)
	}
	return readTree(t, backend), flows
}
