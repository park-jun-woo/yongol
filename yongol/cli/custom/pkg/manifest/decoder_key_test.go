//ff:func feature=manifest type=test control=sequence
//ff:what decoder.key — 중복 키는 MFP-005(첫 것이 이긴다), 병합 키 "<<"는 MFP-007, null·정수·불·목록 키는 MFP-004, 따옴표 친 키는 받는다
package manifest

import "testing"

func TestDecoderKey(t *testing.T) {
	// duplicate keys: second occurrence reported, first one wins
	doc, diags := Parse("manifest.yaml", []byte(""+
		"kind: Project\n"+
		"backend:\n"+
		"  lang: go\n"+
		"  rate_limit:\n"+
		"    Login: {rate: 5}\n"+
		"    Signup: {rate: 1}\n"+
		"    Login: {rate: 9}\n"+
		"  lang: rust\n"+
		"kind: Other\n"))
	expectDiags(t, diags, "MFP-005 7:5", "MFP-005 8:3", "MFP-005 9:1")
	expectMessage(t, diags, 0, `duplicate key "Login" in backend.rate_limit (first at line 5)`)
	expectMessage(t, diags, 1, `duplicate key "lang" in backend (first at line 3)`)
	expectMessage(t, diags, 2, `duplicate key "kind" in the document (first at line 1)`)
	m := doc.Manifest
	if m.Kind != "Project" || m.Backend.Lang != "go" || m.Backend.RateLimit["Login"].Rate != 5 {
		t.Errorf("the first occurrence must win: kind %q lang %q rate %d", m.Kind, m.Backend.Lang, m.Backend.RateLimit["Login"].Rate)
	}
	expectPos(t, doc.Source, "backend.lang", 3, 3)
	expectPos(t, doc.Source, "backend.rate_limit.Login", 5, 5)

	// merge keys: MFP-007 in structs and maps, the merge is not applied
	doc, diags = Parse("manifest.yaml", []byte(""+
		"backend:\n"+
		"  http: &h\n"+
		"    port: 1\n"+
		"  cors:\n"+
		"    <<: *h\n"+
		"  rate_limit:\n"+
		"    <<: {Login: {rate: 1}}\n"))
	expectDiags(t, diags, "MFP-007 5:5", "MFP-007 7:5")
	expectMessage(t, diags, 0, `merge key "<<" is not supported in backend.cors; write the keys out`)
	expectMessage(t, diags, 1, `in backend.rate_limit;`)
	if len(doc.Manifest.Backend.RateLimit) != 0 || doc.Manifest.Backend.HTTP.Port != 1 {
		t.Errorf("merge must not be applied: %+v", doc.Manifest.Backend.RateLimit)
	}

	// key types: only string scalars are accepted
	doc, diags = Parse("manifest.yaml", []byte(""+
		"backend:\n"+
		"  rate_limit:\n"+
		"    1: {rate: 1}\n"+
		"    ~: {rate: 2}\n"+
		"    true: {rate: 3}\n"+
		"    ? [a]\n"+
		"    : {rate: 4}\n"+
		"    \"2\": {rate: 5}\n"+
		"    Login: {rate: 6}\n"+
		"7: x\n"))
	expectDiags(t, diags, "MFP-004 3:5", "MFP-004 4:5", "MFP-004 5:5", "MFP-004 6:7", "MFP-004 10:1")
	expectMessage(t, diags, 0, `keys in backend.rate_limit must be strings, got !!int "1"`)
	expectMessage(t, diags, 1, `got !!null "~"`)
	expectMessage(t, diags, 2, `got !!bool "true"`)
	expectMessage(t, diags, 3, `got a list`)
	expectMessage(t, diags, 4, `keys in the document must be strings`)
	rl := doc.Manifest.Backend.RateLimit
	if len(rl) != 2 || rl["2"].Rate != 5 || rl["Login"].Rate != 6 {
		t.Errorf("only string keys are read: %v", rl)
	}
}
