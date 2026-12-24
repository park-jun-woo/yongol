//ff:func feature=cli type=test control=sequence
//ff:what checkOpenAPI — 파일 하나, app 폴더 하나, specs 폴더는 app 폴더마다 api/openapi.yaml을 읽고 app끼리 operationId가 겹치면 OAV-008
package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckOpenAPI(t *testing.T) {
	dir := writeTree(t, map[string]string{"manifest.yaml": goodManifest, "shop/api/openapi.yaml": goodOpenAPI})
	if diags := checkOpenAPI(dir, true, checkOptions{}); len(diags) != 0 {
		t.Errorf("specs: %v", diags)
	}
	if diags := checkOpenAPI(filepath.Join(dir, "shop"), true, checkOptions{}); len(diags) != 0 {
		t.Errorf("app folder: %v", diags)
	}
	multi := writeTree(t, map[string]string{"manifest.yaml": appsManifest, "admin/api/openapi.yaml": "openapi: [", "shop/api/openapi.yaml": goodOpenAPI})
	if diags := checkOpenAPI(multi, true, checkOptions{}); len(diags) != 1 || diags[0].Code != openapi.CodeSyntax || diags[0].Level != diagnostic.LevelCheck || diags[0].Phase != diagnostic.PhaseParse || !strings.Contains(diags[0].File, "admin") {
		t.Errorf("apps: %v", diags)
	}
	dup := writeTree(t, map[string]string{"manifest.yaml": appsManifest, "admin/api/openapi.yaml": goodOpenAPI, "shop/api/openapi.yaml": goodOpenAPI})
	if got := codesText(checkOpenAPI(dup, true, checkOptions{})); !strings.Contains(got, "OAV-008") {
		t.Errorf("operationId in two apps: %s", got)
	}
	if diags := checkOpenAPI(filepath.Join(dir, "shop/api/openapi.yaml"), false, checkOptions{}); len(diags) != 0 {
		t.Errorf("file: %v", diags)
	}
}
