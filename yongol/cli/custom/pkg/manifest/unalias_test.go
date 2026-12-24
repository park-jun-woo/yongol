//ff:func feature=manifest type=test control=sequence
//ff:what unalias — 별칭 값·키는 풀려 정상 값이 되고, 키 위치·진단은 별칭이 적힌 자리를 쓴다
package manifest

import "testing"

func TestUnalias(t *testing.T) {
	doc := mustParse(t, ""+
		"kind: &k apiVersion\n"+
		"*k : yongol/v1\n"+
		"metadata:\n"+
		"  name: &n app\n"+
		"  description: *n\n"+
		"backend:\n"+
		"  middleware: &mw [a, b]\n"+
		"  rate_limit:\n"+
		"    *n : {rate: 2}\n"+
		"  cors:\n"+
		"    allow_methods: *mw\n")
	m := doc.Manifest
	if m.Kind != "apiVersion" || m.APIVersion != "yongol/v1" || m.Metadata.Description != "app" {
		t.Errorf("aliases not followed: %+v", m)
	}
	if m.Backend.RateLimit["app"] == nil || len(m.Backend.CORS.AllowMethods) != 2 || m.Backend.CORS.AllowMethods[1] != "b" {
		t.Errorf("aliased map key or list not followed: %v %+v", m.Backend.RateLimit, m.Backend.CORS)
	}
	expectPos(t, doc.Source, "apiVersion", 2, 1)
	expectPos(t, doc.Source, "backend.rate_limit.app", 9, 5)
	_, diags := Parse("manifest.yaml", []byte("&k kind: x\n*k : y\n&u extra: 1\n*u : 2\n"))
	expectDiags(t, diags, "MFP-005 2:1", "MFP-003 3:1", "MFP-005 4:1")
	expectMessage(t, diags, 0, `duplicate key "kind" in the document (first at line 1)`)
}
