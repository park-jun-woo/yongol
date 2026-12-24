//ff:func feature=generate type=test control=iteration dimension=1
//ff:what Generate 시험 — 복사 단계(app별 Hurl), manifest·모듈이 없으면 백엔드 없음, 모듈이 있으면 백엔드 생성(오류 전달), 복사 실패
package generate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestGenerate(t *testing.T) {
	specs := writeTree(t, map[string]string{"internal/pay/pay.go": "package pay\n", "shop/tests/smoke.hurl": "GET x\n"})
	apps := map[string]*yongol.App{"shop": {}}
	for _, m := range []*manifest.Document{nil, {}, {Manifest: &manifest.Manifest{}}} {
		arts := t.TempDir()
		if err := Generate(&yongol.Fullstack{SpecsDir: specs, Manifest: m, Apps: apps}, arts); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(arts, "backend/internal/pay/pay.go")); err != nil {
			t.Error(err)
		}
		if _, err := os.Stat(filepath.Join(arts, "tests/shop/smoke.hurl")); err != nil {
			t.Error(err)
		}
		if _, err := os.Stat(filepath.Join(arts, "backend", "go.mod")); !os.IsNotExist(err) {
			t.Errorf("no backend module: go.mod written (%v)", err)
		}
	}
	withModule := &manifest.Document{Manifest: &manifest.Manifest{Backend: manifest.Backend{Module: "m"}}}
	if err := Generate(&yongol.Fullstack{SpecsDir: specs, Manifest: withModule, Apps: apps}, t.TempDir()); err == nil {
		t.Fatal("backend module without OpenAPI: want the backend error")
	}
	blocked := writeTree(t, map[string]string{"backend": "x", "tests": "x"})
	if err := Generate(&yongol.Fullstack{SpecsDir: specs, Apps: apps}, blocked); err == nil {
		t.Fatal("backend is a file: want an error")
	}
	if err := Generate(&yongol.Fullstack{SpecsDir: writeTree(t, map[string]string{"shop/tests/a.hurl": "GET x\n"}), Apps: apps}, blocked); err == nil {
		t.Fatal("tests is a file: want an error")
	}
}
