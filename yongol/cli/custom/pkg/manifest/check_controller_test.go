//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what 컨트롤러 기본값, 프레임워크 짝, OpenCLI의 HTTP 면제 및 프런트엔드 제한
package manifest

import (
	"slices"
	"strings"
	"testing"
)

func TestCheckController(t *testing.T) {
	const cli = "apiVersion: yongol/v1\nkind: Project\nmetadata: {name: demo, version: '0.1.0'}\nroles: []\nbackend:\n  module: example.org/demo\n  tangdown: en\n  controller: opencli\nfrontend: {enabled: false}\n"
	for _, framework := range []string{"", "  framework: cobra\n"} {
		src := strings.Replace(cli, "frontend:", framework+"frontend:", 1)
		r := testReport(t, src, Options{})
		if !r.Generable || len(r.Diagnostics) != 0 {
			t.Fatalf("CLI without HTTP authentication: %v", r.Diagnostics)
		}
	}
	for _, value := range []string{"''", "null", "OpenCLI", "unknown"} {
		r := testReport(t, strings.Replace(cli, "opencli", value, 1), Options{})
		if !slices.Contains(diagCodes(r), CodeMFV075) || r.Generable {
			t.Errorf("controller %q: %v", value, r.Diagnostics)
		}
	}
	for _, tc := range []struct{ from, to, code string }{
		{"enabled: false", "enabled: true", CodeMFV076},
		{"enabled: false", "", CodeMFV058},
		{"opencli", "opencli\n  framework: gin", CodeMFV005},
		{"opencli", "openapi\n  framework: cobra", CodeMFV005},
		{"opencli", "openapi", CodeMFV006},
		{"  controller: opencli\n", "", CodeMFV006},
	} {
		r := testReport(t, strings.Replace(cli, tc.from, tc.to, 1), Options{})
		if !slices.Contains(diagCodes(r), tc.code) || r.Generable {
			t.Errorf("replacement %q: want %s, got %v", tc.to, tc.code, r.Diagnostics)
		}
	}
}
