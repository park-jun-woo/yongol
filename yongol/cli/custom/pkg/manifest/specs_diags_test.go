//ff:func feature=manifest type=test-helper control=iteration dimension=1
//ff:what specsDiags — manifest.yaml 원문을 specs 폴더에 써서(블록을 적은 app마다 app 폴더도 만든다) CLI와 같은 경로(ParseDir, 진단 없으면 Check)로 진단을 받는다
package manifest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// specsDiags writes src as manifest.yaml into a brandFixture specs folder
// and checks it the way `yongl manifest check <specs>` does: ParseDir,
// then Check with that folder when parsing reported nothing. Every app
// block of src gets its app folder (<app>/api/openapi.yaml), so an
// example names its apps by their blocks. It returns every diagnostic.
func specsDiags(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	dir := brandFixture(t)
	if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, diags := ParseDir(dir)
	if len(diags) != 0 {
		return diags
	}
	for name := range doc.Manifest.Apps {
		writeTestFile(t, filepath.Join(dir, name, "api", "openapi.yaml"), []byte("openapi: 3.0.3\n"))
	}
	return Check(doc, Options{Dir: dir}).Diagnostics
}
