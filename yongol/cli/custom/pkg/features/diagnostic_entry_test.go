//ff:func feature=features type=test control=iteration dimension=1
//ff:what op별 진단은 HTTP와 CLI에서 같은 형식 검사를 거치고 승인 해시에 반영된다
package features

import (
	"strings"
	"testing"
)

func TestDiagnosticEntry(t *testing.T) {
	const src = `features:
  - id: files
    name: Files
    desc: Validate input
    ops:
      - op: Validate
        path: POST /validate
        desc: Check files
        diagnostics:
          - code: F1
            severity: ERROR
            summary: Check files
            message: "{{.Subject}}"
            languages: {Go: Go files}
            explain: Long explanation
            verification: Compare
          - {code: G1, severity: guidance, summary: Guide}
      - op: Other
        path: GET /other
        desc: Other checks
        diagnostics:
          - {code: F1, severity: WARNING, summary: Other, message: Warn}
`
	doc := mustParse(t, src)
	if ds := Check(doc); len(ds) != 0 {
		t.Fatalf("%v", ds)
	}
	got := doc.Features[0].Ops[0].Diagnostics[0]
	if got.Languages["Go"] != "Go files" || got.Explain != "Long explanation" || got.Verification != "Compare" {
		t.Fatalf("%+v", got)
	}
	h := Hash(doc).Features["files"]
	doc.Features[0].Ops[0].Diagnostics[0].Summary = "Edited"
	if h == Hash(doc).Features["files"] {
		t.Fatal("changed diagnostics must change the approval hash")
	}
	for _, tc := range []struct{ was, now, code string }{
		{"code: F1", "code: '  '", CodeFTV008},
		{"code: G1", "code: F1", CodeFTV016},
		{"summary: Check files", "summary: '   '", CodeFTV008},
		{"severity: ERROR", "severity: INFO", CodeFTV008},
		{"severity: ERROR", "", CodeFTV008},
		{`message: "{{.Subject}}"`, "", CodeFTV008},
		{"{{.Subject}}", "{{.Subject", CodeFTV008},
		{"diagnostics:\n          - {code: F1, severity: WARNING, summary: Other, message: Warn}", "diagnostics: []", CodeFTV008},
		{"diagnostics:\n          - {code: F1, severity: WARNING, summary: Other, message: Warn}", "diagnostics: null", CodeFTV008},
	} {
		d := mustParse(t, strings.Replace(src, tc.was, tc.now, 1))
		d.Mode = ModeCLI
		if ds := Check(d); len(ds) != 1 || ds[0].Code != tc.code || ds[0].Line < 9 {
			t.Errorf("%q -> %q: %+v", tc.was, tc.now, ds)
		}
	}
	for _, key := range []string{"unknown: x", "languages: {Go: 1}", "summary: false", "code: F2"} {
		_, ds := Parse("features.yaml", []byte(strings.Replace(src, "verification: Compare", key, 1)))
		if len(ds) == 0 {
			t.Errorf("accepted %s", key)
		}
	}
}
