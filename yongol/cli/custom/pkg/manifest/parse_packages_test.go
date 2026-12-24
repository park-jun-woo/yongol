//ff:func feature=manifest type=test control=sequence
//ff:what Parse frontend.packages — 패키지 이름 → 버전 맵으로 읽고, 맵이 아니거나 버전이 문자열이 아니면 MFP-004
package manifest

import "testing"

func TestParsePackages(t *testing.T) {
	m := mustParse(t, ""+
		"frontend:\n"+
		"  enabled: true\n"+
		"  packages:\n"+
		"    uqr: ^0.1.2\n"+
		"    \"@scope/x\": \"~1.0.0\"\n").Manifest
	p := m.Frontend.Packages
	if len(p) != 2 || p["uqr"] != "^0.1.2" || p["@scope/x"] != "~1.0.0" {
		t.Errorf("frontend.packages: %v", p)
	}
	_, diags := Parse("manifest.yaml", []byte(""+
		"frontend:\n"+
		"  packages: [uqr]\n"))
	expectDiags(t, diags, "MFP-004 2:13")
	_, diags = Parse("manifest.yaml", []byte(""+
		"frontend:\n"+
		"  packages:\n"+
		"    uqr: 1\n"))
	expectDiags(t, diags, "MFP-004 3:10")
	expectMessage(t, diags, 0, `frontend.packages.uqr must be a string, got !!int "1"`)
}
