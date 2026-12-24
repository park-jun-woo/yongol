//ff:func feature=generate type=test control=iteration dimension=1
//ff:what checkAuthPackages 시험 — 사용자 패키지 internal/oidc·internal/apikey는 그 블록이 있을 때만 오류이고 Generate는 아무것도 쓰기 전에 멈춘다. 하위·다른 패키지는 괜찮다
package generate

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestCheckAuthPackages(t *testing.T) {
	if err := checkAuthPackages(&yongol.Fullstack{}); err != nil {
		t.Errorf("no manifest: %v", err)
	}
	for path, block := range map[string]manifest.Auth{
		"internal/oidc":   {OIDC: &manifest.OIDC{}},
		"internal/apikey": {APIKey: &manifest.APIKey{}},
	} {
		m := &manifest.Manifest{Backend: manifest.Backend{Auth: &manifest.Auth{}}}
		fs := &yongol.Fullstack{SpecsDir: t.TempDir(), Manifest: &manifest.Document{Manifest: m}, Custom: []custom.Package{{Path: path}}}
		if err := checkAuthPackages(fs); err != nil {
			t.Errorf("%s, no block: %v", path, err)
		}
		m.Backend.Auth = &block
		arts := t.TempDir()
		if err := Generate(fs, arts); err == nil || len(readTree(t, arts)) != 0 {
			t.Errorf("%s beside the block: %v, wrote %v", path, err, readTree(t, arts))
		}
		fs.Custom = []custom.Package{{Path: path + "/extra"}, {Path: "yongol/oidc"}, {Path: "yongol/apikey"}}
		if err := checkAuthPackages(fs); err != nil {
			t.Errorf("%s, other packages: %v", path, err)
		}
	}
}
