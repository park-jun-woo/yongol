//ff:func feature=manifest type=test-helper control=sequence
//ff:what testInput — YAML 원문을 엄격 파싱해 탐지 함수 입력을 만든다(파싱 진단이 있으면 실패)
package manifest

import (
	"testing"
)

// testInput parses src strictly and returns the detector input. A parse
// diagnostic fails the test: rule tests must start from a readable manifest.
func testInput(t *testing.T, src string) *input {
	t.Helper()
	doc, diags := Parse("manifest.yaml", []byte(src))
	if len(diags) > 0 {
		t.Fatalf("parse: %v", diags)
	}
	return &input{m: doc.Manifest, e: Resolve(doc.Manifest)}
}
