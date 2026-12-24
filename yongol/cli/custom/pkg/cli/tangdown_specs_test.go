//ff:func feature=cli type=test control=iteration dimension=1
//ff:what tangdownSpecs — services 폴더, app 폴더(services 없으면 YGP-002), services 아래 파일, services 밖 파일은 YGP-002
package cli

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTangdownSpecs(t *testing.T) {
	dir := writeTree(t, map[string]string{"shop/services/a/B.md": "", "other/x.md": ""})
	app := filepath.Join(dir, "shop")
	outside := filepath.Join(dir, "other/x.md")
	for _, c := range []struct {
		path, app, only string
		isDir           bool
		diag            string // message of the YGP-002 diagnostic; empty for none
	}{
		{filepath.Join(app, "services") + "/", app, "", true, ""},
		{app, app, "", true, ""},
		{dir, dir, "", true, dir + " has no services/ directory (give services/, the app folder holding it, or the specs directory)"},
		{filepath.Join(app, "services/a/B.md"), app, filepath.Join(app, "services/a/B.md"), false, ""},
		{outside, "", "", false, outside + " is not under a services/ directory"},
	} {
		s, only, diags := tangdownSpecs(c.path, c.isDir)
		if s != c.app || only != c.only || (len(diags) == 1) != (c.diag != "") || len(diags) > 1 {
			t.Errorf("%s: %q %q %v", c.path, s, only, diags)
			continue
		}
		if c.diag != "" && (diags[0].Code != tangdown.CodeLayout || diags[0].Message != c.diag || diags[0].Level != diagnostic.LevelCheck) {
			t.Errorf("%s: %+v", c.path, diags[0])
		}
	}
}
