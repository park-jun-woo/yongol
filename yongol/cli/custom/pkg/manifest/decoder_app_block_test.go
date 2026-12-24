//ff:func feature=manifest type=test control=sequence
//ff:what appBlock — 루트의 kebab 키는 맵·빈 값이면 app 블록, 값이 스칼라·목록이거나 kebab이 아니면 MFP-003, 블록 안 옛 키(openapi)도 MFP-003
package manifest

import "testing"

func TestAppBlock(t *testing.T) {
	doc, diags := Parse("manifest.yaml", []byte("admin:\n  route_prefix: /admin\npublic:\nback-office: {domains: [b.example.com]}\n"))
	expectDiags(t, diags)
	if a := doc.Manifest.Apps; len(a) != 3 || a["admin"].RoutePrefix != "/admin" || a["public"] != nil || a["back-office"].Domains[0] != "b.example.com" {
		t.Errorf("apps: %+v", a)
	}
	_, diags = Parse("manifest.yaml", []byte("kindd: x\nlist: [a]\nMy_App: {}\nadmin:\n  openapi: api/admin.yaml\n"))
	expectDiags(t, diags, "MFP-003 1:1", "MFP-003 2:1", "MFP-003 3:1", "MFP-003 5:3")
}
