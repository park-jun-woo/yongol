//ff:func feature=generate type=test control=sequence
//ff:what checkOIDCPackage 시험 — 사용자 패키지 internal/oidc는 블록이 있을 때만 오류이고 Generate는 아무것도 쓰기 전에 멈춘다. 하위·다른 패키지는 괜찮다
package generate

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestCheckOIDCPackage(t *testing.T) {
	m := &manifest.Manifest{Backend: manifest.Backend{Auth: &manifest.Auth{}}}
	fs := &yongol.Fullstack{SpecsDir: t.TempDir(), Manifest: &manifest.Document{Manifest: m}, Custom: []custom.Package{{Path: "internal/oidc"}}}
	if err := checkOIDCPackage(fs); err != nil {
		t.Errorf("no block: %v", err)
	}
	if err := checkOIDCPackage(&yongol.Fullstack{}); err != nil {
		t.Errorf("no manifest: %v", err)
	}
	m.Backend.Auth.OIDC = &manifest.OIDC{}
	arts := t.TempDir()
	if err := Generate(fs, arts); err == nil || len(readTree(t, arts)) != 0 {
		t.Errorf("user package beside the block: %v, wrote %v", err, readTree(t, arts))
	}
	fs.Custom = []custom.Package{{Path: "internal/oidc/extra"}, {Path: "yongol/oidc"}}
	if err := checkOIDCPackage(fs); err != nil {
		t.Errorf("other packages: %v", err)
	}
}
