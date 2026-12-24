//ff:func feature=asyncapi type=test control=sequence
//ff:what ParseFile — 없는 파일과 폴더는 AAP-001이고 위치는 경로만
package asyncapi

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseFile(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "asyncapi.yaml")
	doc, ds := ParseFile(missing)
	if doc != nil || len(ds) != 1 || ds[0].Code != CodeRead || ds[0].Phase != diagnostic.PhaseParse || ds[0].Pos != (diagnostic.Pos{File: missing}) {
		t.Errorf("missing file: %v %v", doc, ds)
	}
	if _, ds := ParseFile(dir); len(ds) != 1 || ds[0].Code != CodeRead {
		t.Errorf("folder: %v", ds)
	}
}
