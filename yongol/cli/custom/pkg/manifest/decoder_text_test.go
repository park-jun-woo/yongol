//ff:func feature=manifest type=test control=sequence
//ff:what decoder.text — 클레임 꼴이 틀리면(빈 키 ":int64", 콜론 둘 "a:b:c") 값 위치에 MFP-008, 문자열이 아니면 MFP-004, "key"만 적으면 타입이 빈 클레임
package manifest

import (
	"testing"
)

func TestDecoderText(t *testing.T) {
	doc, diags := Parse("manifest.yaml", []byte(""+
		"backend:\n"+
		"  auth:\n"+
		"    claims:\n"+
		"      ID: \":int64\"\n"+
		"      Org: a:b:c\n"+
		"      Num: 5\n"+
		"      Map: {k: v}\n"+
		"      Email: email\n"))
	expectDiags(t, diags, "MFP-008 4:11", "MFP-008 5:12", "MFP-004 6:12", "MFP-004 7:12")
	expectMessage(t, diags, 0, `backend.auth.claims.ID: claim must be written "key:type" (empty key)`)
	expectMessage(t, diags, 1, `backend.auth.claims.Org: claim must be written "key:type" (more than one ':')`)
	expectMessage(t, diags, 2, `backend.auth.claims.Num must be a string, got !!int "5"`)
	expectMessage(t, diags, 3, `backend.auth.claims.Map must be a string, got a mapping`)
	if c := doc.Manifest.Backend.Auth.Claims["Email"]; c != (Claim{Key: "email"}) {
		t.Errorf("claim without type: %+v", c)
	}
}
