//ff:func feature=orchestrator type=test control=sequence
//ff:what parseApp 시험 — 프런트엔드가 꺼지면 STML·style.css를 읽지 않고, 켜지면 app의 frontend/와 style.css를 읽는다(없으면 진단)
package yongol

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestParseApp(t *testing.T) {
	dir := writeTree(t, accountFiles)
	fs := &Fullstack{SpecsDir: dir}
	m := &manifest.Manifest{}
	m.Backend.Tangdown = "ko"
	off := parseApp(fs, "account", m, &manifest.Effective{Controllers: []string{manifest.ControllerOpenAPI}, Features: "features.yaml"})
	switch {
	case off.Frontend != nil || off.Style != nil || len(fs.ParseDiagnostics) != 0:
		t.Fatalf("off: %+v %v", off, fs.ParseDiagnostics)
	case off.Features == nil || off.OpenAPI == nil || len(off.Services.Docs) != 1 || len(off.HurlFiles) != 1:
		t.Fatalf("off items: %+v", off)
	case off.Presences[KindOpenAPI] != SSOTPopulated || off.Presences[KindFeatures] != SSOTPopulated || off.Presences[KindSTML] != SSOTAbsent:
		t.Fatalf("off presences: %v", off.Presences)
	}
	on := parseApp(fs, "account", m, &manifest.Effective{Controllers: []string{manifest.ControllerOpenAPI}, Features: "features.yaml", Frontend: true})
	if on.Presences[KindSTML] != SSOTAbsent || on.Presences[KindStyle] != SSOTAbsent || len(fs.ParseDiagnostics) == 0 {
		t.Fatalf("on without frontend/ and style.css: %+v %v", on, fs.ParseDiagnostics)
	}
}
