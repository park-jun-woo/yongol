//ff:func feature=manifest type=test-helper control=iteration dimension=1
//ff:what testReport — YAML 원문을 엄격 파싱해 Check한 Report(파싱 진단·내부 오류 MFV-056은 실패)
package manifest

import (
	"testing"
)

// testReport parses src strictly and checks it with opt.
func testReport(t *testing.T, src string, opt Options) Report {
	t.Helper()
	doc, diags := Parse("manifest.yaml", []byte(src))
	if len(diags) > 0 {
		t.Fatalf("parse: %v", diags)
	}
	r := Check(doc, opt)
	for _, d := range r.Diagnostics {
		if d.Code == CodeInternal {
			t.Fatalf("check: %v", d)
		}
	}
	return r
}
