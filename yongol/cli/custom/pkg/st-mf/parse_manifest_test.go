//ff:func feature=stmf type=test-helper control=sequence
//ff:what parseManifest — 시험용 manifest 원문을 파싱한다(parse 진단이 있으면 실패)
package stmf

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// parseManifest parses src as manifest.yaml and fails the test on any
// parse diagnostic. The cross rules read only the keys written, so the
// example manifests hold only the keys their rule needs.
func parseManifest(t *testing.T, src string) *manifest.Document {
	t.Helper()
	m, diags := manifest.Parse("manifest.yaml", []byte(src))
	if len(diags) != 0 {
		t.Fatalf("manifest parse: %v", diags)
	}
	return m
}
