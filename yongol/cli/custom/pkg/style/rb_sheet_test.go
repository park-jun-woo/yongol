//ff:func feature=style type=test-helper control=sequence
//ff:what rbSheet — 원문을 주어진 경로의 style.css로 진단 없이 읽는다
package style

import "testing"

// rbSheet parses src as the sheet at path and fails on any diagnostic.
func rbSheet(t *testing.T, path, src string) *Sheet {
	t.Helper()
	s, diags := Parse(path, []byte(src))
	if len(diags) != 0 {
		t.Fatalf("%s: unexpected diagnostics: %v", path, diags)
	}
	return s
}
