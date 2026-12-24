//ff:func feature=cli type=test control=sequence
//ff:what appScope — 다른 app 폴더의 진단만 빠지고 자기 app·공용 SSOT·파일 없는 진단은 남는다
package cli

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestAppScope(t *testing.T) {
	specs := t.TempDir()
	at := func(rel string) diagnostic.Diagnostic {
		d := diagnostic.Diagnostic{Code: rel}
		if rel != "" {
			d.File = filepath.Join(specs, rel)
		}
		return d
	}
	diags := []diagnostic.Diagnostic{at("shop/api/openapi.yaml"), at("admin/api/openapi.yaml"), at("manifest.yaml"), at("dbs/main/main.sql"), at("")}
	got := codesText(appScope(diags, specs, "shop", []string{"admin", "shop"}))
	if got != codesText([]diagnostic.Diagnostic{diags[0], diags[2], diags[3], diags[4]}) {
		t.Errorf("shop scope: %s", got)
	}
	if got := appScope(nil, specs, "shop", nil); got != nil {
		t.Errorf("none: %v", got)
	}
}
