//ff:func feature=style type=test-helper control=sequence
//ff:what mustParse — 진단 없이 파싱되어야 하는 원문을 style.css로 읽어 Sheet를 돌려준다
package style

import "testing"

// mustParse parses src as style.css and fails on any diagnostic.
func mustParse(t *testing.T, src string) *Sheet {
	t.Helper()
	s, diags := Parse("style.css", []byte(src))
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	return s
}
