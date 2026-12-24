//ff:func feature=manifest type=test control=sequence
//ff:what Parse 없앤 키 — frontend.theme·frontend.design은 MFP-003에 style.css로, frontend.style·domains는 app 폴더로, backend.auth.roles는 features roles로, backend.databases는 specs/dbs/<이름>/ 폴더로 옮기라는 안내가 붙고, 다른 모르는 키는 안내가 없다
package manifest

import (
	"strings"
	"testing"
)

func TestParseRetiredKey(t *testing.T) {
	_, diags := Parse("manifest.yaml", []byte(""+
		"frontend:\n"+
		"  theme:\n"+
		"    primary: \"#2563eb\"\n"+
		"  design: DESIGN.md\n"+
		"  styles: x.css\n"+
		"  style: style.css\n"+
		"domains:\n"+
		"  admin:\n"+
		"    theme: dark\n"+
		"backend:\n"+
		"  auth:\n"+
		"    roles: [admin, member]\n"+
		"  databases:\n"+
		"    default: {}\n"))
	expectDiags(t, diags, "MFP-003 2:3", "MFP-003 4:3", "MFP-003 5:3", "MFP-003 6:3", "MFP-003 7:1", "MFP-003 12:5", "MFP-003 13:3")
	expectMessage(t, diags, 0, `unknown key "theme" in frontend; known keys: auth, bundler, defaultLayout, enabled, framework, index, lang, name, packages`)
	if a := diags[0].Advice; !strings.Contains(a, "@theme") || !strings.Contains(a, "specs/<app>/style.css") {
		t.Errorf("frontend.theme advice: %q", a)
	}
	if a := diags[1].Advice; !strings.Contains(a, "DESIGN.md") || !strings.Contains(a, "specs/<app>/style.css") {
		t.Errorf("frontend.design advice: %q", a)
	}
	if a := diags[3].Advice; !strings.Contains(a, "specs/<app>/style.css") || !strings.Contains(a, "no shared sheet") {
		t.Errorf("frontend.style advice: %q", a)
	}
	if a := diags[4].Advice; !strings.Contains(a, "specs/<app>/") || !strings.Contains(a, "<app>:") {
		t.Errorf("domains advice: %q", a)
	}
	if a := diags[5].Advice; !strings.Contains(a, "manifest root roles:") {
		t.Errorf("backend.auth.roles advice: %q", a)
	}
	if a := diags[6].Advice; !strings.Contains(a, "specs/dbs/<name>/") || !strings.Contains(a, "models/<featureId>/") {
		t.Errorf("backend.databases advice: %q", a)
	}
	if diags[2].Advice != "" {
		t.Errorf("other unknown keys carry no advice: %q", diags[2].Advice)
	}
}
