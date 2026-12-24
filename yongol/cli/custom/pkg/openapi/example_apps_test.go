//ff:func feature=openapi type=test-helper control=iteration dimension=1
//ff:what exampleApps — 여러 파일 예(---로 나눔, 첫 줄 주석이 specs/<app>/api/openapi.yaml)를 app별 문서로 읽는다
package openapi

import (
	"strings"
	"testing"
)

// exampleApps reads a multi-file example: documents separated by a line
// "---", each opening with a comment line naming its file
// specs/<app>/api/openapi.yaml. Each is written under a temporary folder
// and parsed (ParseApps), so positions are real files.
func exampleApps(t *testing.T, src string) map[string]*Document {
	t.Helper()
	dir := t.TempDir()
	var apps []string
	for _, part := range strings.Split(src, "\n---\n") {
		head, _, _ := strings.Cut(part, "\n")
		app := strings.TrimSuffix(strings.TrimPrefix(head, "# specs/"), "/api/openapi.yaml")
		writeFile(t, dir, app+"/api/openapi.yaml", part)
		apps = append(apps, app)
	}
	docs, ds := ParseApps(dir, apps)
	if len(ds) != 0 {
		t.Fatalf("example files: %v", ds)
	}
	return docs
}
