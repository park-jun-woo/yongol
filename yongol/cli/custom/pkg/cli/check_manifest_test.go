//ff:func feature=cli type=test control=sequence
//ff:what checkManifest — 파일·폴더(로고는 manifest.yaml이 있는 폴더 기준으로 읽는다), 파싱 실패면 검사 생략, 검사 진단, 로고가 없으면 MFV-061, frontend.enabled: false면 잘못된 style 경로도 MFV-060 없음
package cli

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckManifest(t *testing.T) {
	good := writeTree(t, map[string]string{"manifest.yaml": goodBrandManifest, "brand/logo.png": goodLogo})
	if diags := checkManifest(filepath.Join(good, "manifest.yaml"), false, checkOptions{}); !diagnostic.Generable(diags) {
		t.Errorf("file: %v", diags)
	}
	if diags := checkManifest(good, true, checkOptions{}); !diagnostic.Generable(diags) {
		t.Errorf("dir: %v", diags)
	}
	bad := writeTree(t, map[string]string{"manifest.yaml": "x: ["})
	if diags := checkManifest(filepath.Join(bad, "manifest.yaml"), false, checkOptions{}); len(diags) != 1 || diags[0].Code != manifest.CodeSyntax {
		t.Errorf("parse: %v", diags)
	}
	empty := writeTree(t, map[string]string{"manifest.yaml": "apiVersion: yongol/v1\n"})
	if diags := checkManifest(filepath.Join(empty, "manifest.yaml"), false, checkOptions{}); diagnostic.Generable(diags) {
		t.Errorf("check: %v", diags)
	}
	noLogo := writeTree(t, map[string]string{"manifest.yaml": goodManifest})
	if diags := checkManifest(noLogo, true, checkOptions{}); !slices.ContainsFunc(diags, func(d diagnostic.Diagnostic) bool { return d.Code == manifest.CodeMFV061 }) {
		t.Errorf("no logo: %v", diags)
	}
	off := writeTree(t, map[string]string{"manifest.yaml": offManifest})
	if diags := checkManifest(off, true, checkOptions{}); slices.ContainsFunc(diags, func(d diagnostic.Diagnostic) bool { return d.Code == manifest.CodeMFV061 }) {
		t.Errorf("frontend off: %v", diags)
	}
}
