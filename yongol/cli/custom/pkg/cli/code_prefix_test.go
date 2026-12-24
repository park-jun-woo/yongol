//ff:func feature=cli type=test control=iteration dimension=1
//ff:what codePrefix — 단독 코드는 두 글자, 교차 코드는 네 글자, 하이픈이 없거나 종류 글자 앞이 비면 빈 문자열
package cli

import "testing"

func TestCodePrefix(t *testing.T) {
	for code, want := range map[string]string{
		"FTP-001":   "FT",
		"YGC-001":   "YG",
		"TGV-030":   "TG",
		"FTOAV-001": "FTOA",
		"CSSTL-002": "CSST",
		"V-001":     "",
		"-001":      "",
		"FTP":       "",
		"":          "",
	} {
		if got := codePrefix(code); got != want {
			t.Errorf("codePrefix(%q) = %q, want %q", code, got, want)
		}
	}
}
