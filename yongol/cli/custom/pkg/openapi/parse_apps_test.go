//ff:func feature=openapi type=test control=sequence
//ff:what ParseApps — app 이름 키로 파싱하고, 없는 파일은 비우고, 진단은 모은다
package openapi

import (
	"testing"
)

func TestParseApps(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "public/api/openapi.yaml", validDoc)
	writeFile(t, dir, "admin/api/openapi.yaml", "openapi: [\n")
	docs, ds := ParseApps(dir, []string{"public", "admin", "later"})
	if len(docs) != 2 || docs["public"] == nil || docs["public"].T == nil || docs["admin"].T != nil || docs["later"] != nil {
		t.Errorf("apps: %v", docs)
	}
	if len(ds) != 1 || ds[0].Code != CodeSyntax {
		t.Errorf("diags: %v", ds)
	}
}
