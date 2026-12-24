//ff:func feature=manifest type=test-helper control=sequence
//ff:what mustParse — 진단 없이 파싱되어야 하는 YAML을 읽어 Document를 돌려준다
package manifest

import (
	"testing"
)

// mustParse parses src as manifest.yaml and fails on any diagnostic.
func mustParse(t *testing.T, src string) *Document {
	t.Helper()
	doc, diags := Parse("manifest.yaml", []byte(src))
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	return doc
}
