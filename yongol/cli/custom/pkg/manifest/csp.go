//ff:type feature=manifest type=model
//ff:what CSP — Content-Security-Policy 설정
package manifest

// CSP is backend.security_headers.csp. Directives maps a directive name
// (default-src, ...) to its source list.
type CSP struct {
	Enabled    *bool               `yaml:"enabled"`
	ReportOnly *bool               `yaml:"report_only"`
	Directives map[string][]string `yaml:"directives"`
}
