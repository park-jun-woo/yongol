//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what 실제 파일 — OPENAPI_CORPUS(파일 목록)의 openapi: 3.1.0 파일은 진단 없이 읽고 연산이 있고, 다른 버전 파일(예: 3.0.3)은 OAP-005 하나만 낸다(없으면 건너뜀)
package openapi

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRealFiles parses real OpenAPI files. OPENAPI_CORPUS lists files,
// separated like PATH; the test is skipped when it is unset, so the
// package does not depend on files outside the repository. A file that
// declares a version without a rule set (the 3.0.3 files of older
// projects) must give exactly one OAP-005 and no document.
func TestRealFiles(t *testing.T) {
	list := os.Getenv("OPENAPI_CORPUS")
	if list == "" {
		t.Skip("OPENAPI_CORPUS is not set")
	}
	for _, path := range filepath.SplitList(list) {
		data, _ := os.ReadFile(path)
		v, _, _ := declaredVersion(path, data)
		doc, diags := ParseFile(path)
		_, supported := ruleSets()[v]
		unsupportedOK := !supported && doc.T == nil && len(diags) == 1 && diags[0].Code == CodeVersion
		supportedOK := supported && doc.T != nil && len(doc.T.Paths.Map()) != 0 && len(diags) == 0
		if !unsupportedOK && !supportedOK {
			t.Errorf("%s (openapi %q): diagnostics %v", path, v, diags)
		}
	}
}
