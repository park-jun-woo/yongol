//ff:func feature=external type=test control=iteration dimension=1
//ff:what Generate ParseDir 시험 — shop·escrow 생성물이 custom.ParseDir 진단 0, Funcs 항목 수가 맞고 Usage가 읽힌다
package external

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/pkg/custom"
)

// TestGenerateParseDir checks that tangdown pkg/custom finds nothing in the
// generated packages: the shop fixture and the escrow document of the old
// yongol.
func TestGenerateParseDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "internal")
	for _, name := range []string{"shop", "escrow"} {
		if _, err := Generate("testdata/"+name+".openapi.yaml", filepath.Join(dir, name)); err != nil {
			t.Fatal(name, err)
		}
	}
	pkgs, diags := custom.ParseDir(dir)
	for _, d := range diags {
		t.Errorf("diagnostic: %v", d)
	}
	funcs := map[string]int{}
	for _, p := range pkgs {
		for _, f := range p.Funcs {
			if !f.UsageKnown || len(f.In) == 0 {
				t.Errorf("%s.%s: usage not read (%v)", p.Name, f.Name, f.In)
			}
		}
		funcs[p.Name] = len(p.Funcs)
	}
	if funcs["shop"] != 5 || funcs["escrow"] != 4 {
		t.Errorf("Funcs per package = %v, want shop 5, escrow 4", funcs)
	}
}
