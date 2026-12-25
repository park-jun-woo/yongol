//ff:func feature=generate type=generator control=sequence
//ff:what generateRequests — 요청 하나가 업무에 닿기까지: 작업 찾기·인증·검증(validate_request.go)과 본문 읽기와 그 자리(request_body.go)와 HTML 거부·정제(request_html.go)
package generate

import "path/filepath"

// generateRequests writes the request checks of the HTTP server into dir,
// a folder of package pkg.
func generateRequests(dir, pkg string, p httpPolicy) error {
	d := bodyFor(p, pkg)
	if err := renderTemplate("request_body.go.tmpl", filepath.Join(dir, "request_body.go"), d); err != nil {
		return err
	}
	if err := renderTemplate("request_html.go.tmpl", filepath.Join(dir, "request_html.go"), d); err != nil {
		return err
	}
	return renderTemplate("validate_request.go.tmpl", filepath.Join(dir, "validate_request.go"), d)
}
