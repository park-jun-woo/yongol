//ff:func feature=manifest type=test control=sequence
//ff:what Parse 레거시 회귀 — 옛 키 allowed_origins, rate_limit의 rpm·by가 조용히 버려지지 않고 MFP-003으로 걸린다
package manifest

import "testing"

func TestParseLegacy(t *testing.T) {
	_, diags := Parse("manifest.yaml", []byte(""+
		"backend:\n"+
		"  cors:\n"+
		"    allowed_origins: [\"https://a.example\"]\n"+
		"  rate_limit:\n"+
		"    Login:\n"+
		"      rpm: 5\n"+
		"      by: ip\n"))
	expectDiags(t, diags, "MFP-003 3:5", "MFP-003 6:7", "MFP-003 7:7")
	expectMessage(t, diags, 0, `unknown key "allowed_origins" in backend.cors; known keys: allow_credentials, allow_headers, allow_methods, allow_origins,`)
	expectMessage(t, diags, 1, `unknown key "rpm" in backend.rate_limit.Login; known keys: key, period, rate`)
	expectMessage(t, diags, 2, `unknown key "by" in backend.rate_limit.Login`)
}
