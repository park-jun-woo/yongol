//ff:func feature=manifest type=test control=sequence
//ff:what Parse 모르는 키 — MFP-003이 여러 개면 모두 정확한 줄·열로 보고되고 아는 키 목록을 적는다
package manifest

import "testing"

func TestParseUnknownKey(t *testing.T) {
	doc, diags := Parse("manifest.yaml", []byte(""+
		"kind: Project\n"+
		"backend:\n"+
		"  langg: go\n"+
		"  lang: go\n"+
		"  auth:\n"+
		"    typ: jwt\n"+
		"extra: 1\n"))
	expectDiags(t, diags, "MFP-003 3:3", "MFP-003 6:5", "MFP-003 7:1")
	expectMessage(t, diags, 0, `unknown key "langg" in backend; known keys: auth, controller, cors, error, framework, http, lang, middleware, module, observability, rate_limit, security_headers`)
	expectMessage(t, diags, 1, `unknown key "typ" in backend.auth;`)
	expectMessage(t, diags, 2, `unknown key "extra" in the document; known keys: apiVersion, authz,`)
	if doc.Manifest.Kind != "Project" || doc.Manifest.Backend.Lang != "go" || doc.Manifest.Backend.Auth == nil {
		t.Errorf("known keys beside unknown ones must still be read: %+v", doc.Manifest.Backend)
	}
	if _, ok := doc.Source.Positions["backend.langg"]; !ok {
		t.Errorf("an unknown key's position is still recorded")
	}
}
