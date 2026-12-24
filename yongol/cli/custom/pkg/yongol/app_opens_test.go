//ff:func feature=orchestrator type=test control=iteration dimension=1
//ff:what 복합 읽기 — app마다 가진 계약만 읽고 Hurl은 OpenAPI가 있는 app만, 문 판정과 path 방식, 깨진 계약의 진단
package yongol

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestAppOpens(t *testing.T) {
	const cli = "opencliVersion: 1.0.0-alpha.16\ninfo: {title: T, binary: tool, version: \"1.0.0\"}\ncommands:\n  tool me: {kind: action, x-tangdown: GetMe}\n"
	files := map[string]string{
		"both/features.yaml":    accountFeatures,
		"both/api/openapi.yaml": accountOpenAPI,
		"both/api/opencli.yaml": cli,
		"both/tests/me.hurl":    "GET http://localhost/me\nHTTP 200\n",
		"tool/features.yaml":    accountFeatures,
		"tool/api/opencli.yaml": cli,
		"tool/tests/wrong.hurl": "not Hurl",
		"web/features.yaml":     accountFeatures,
		"web/api/openapi.yaml":  "broken: [",
		"manifest.yaml":         strings.Replace(backendManifest, "backend:", "backend:\n  controller: [openapi, opencli]", 1) + offFrontend,
	}
	fs := ParseAll(writeTree(t, files))
	for name, want := range map[string][2]bool{"both": {true, true}, "tool": {false, true}, "web": {true, false}} {
		a := fs.Apps[name]
		if a.Opens(features.DoorHTTP) != want[0] || a.Opens(features.DoorCLI) != want[1] || a.Opens(features.DoorWS) {
			t.Errorf("%s doors: %v", name, a.Presences)
		}
		if a.Features.Mode != features.ModeMixed || (a.OpenCLI != nil) != want[1] {
			t.Errorf("%s: mode %d, OpenCLI %v", name, a.Features.Mode, a.OpenCLI != nil)
		}
	}
	if fs.Apps["both"].OpenAPI == nil || len(fs.Apps["both"].HurlFiles) != 1 || fs.Apps["tool"].HurlFiles != nil || fs.Apps["tool"].OpenAPI != nil {
		t.Errorf("both %+v tool %+v", fs.Apps["both"], fs.Apps["tool"])
	}
	for _, d := range fs.ParseDiagnostics {
		if !strings.HasSuffix(d.File, filepath.Join("web", "api", "openapi.yaml")) {
			t.Errorf("only the broken contract is wrong: %v", d)
		}
	}
	if len(fs.ParseDiagnostics) == 0 {
		t.Error("the broken contract must be reported")
	}
	one := manifest.Resolve(&manifest.Manifest{Backend: manifest.Backend{Controller: manifest.ControllerOpenCLI}})
	if PathMode(one) != features.ModeCLI || PathMode(manifest.Resolve(&manifest.Manifest{})) != features.ModeHTTP {
		t.Error("one contract keeps its mode")
	}
}
