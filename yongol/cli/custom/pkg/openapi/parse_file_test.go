//ff:func feature=openapi type=test control=sequence
//ff:what ParseFile — 없는 파일은 OAP-001와 T 없는 문서, 있는 파일은 Parse 결과
package openapi

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseFile(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "nope.yaml")
	doc, ds := ParseFile(missing)
	if doc == nil || doc.T != nil || doc.File != missing || len(ds) != 1 || ds[0].Code != CodeRead || ds[0].Phase != diagnostic.PhaseParse || ds[0].Level != diagnostic.LevelCheck || ds[0].File != missing {
		t.Fatalf("missing: doc=%+v diags=%v", doc, ds)
	}
	p := writeFile(t, dir, "api/openapi.yaml", validDoc)
	doc, ds = ParseFile(p)
	if len(ds) != 0 || doc.T == nil || doc.File != p {
		t.Fatalf("valid: doc=%+v diags=%v", doc, ds)
	}
}
