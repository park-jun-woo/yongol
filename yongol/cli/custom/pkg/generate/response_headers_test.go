//ff:func feature=generate type=test control=iteration dimension=1
//ff:what responseHeaders 시험 — Referrer-Policy의 기본값은 통문의 헤더 인증에서만 same-origin이고, 명시한 값과 끈 헤더는 그대로다
package generate

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestResponseHeadersReferrerPolicy(t *testing.T) {
	off := false
	tongmun := &manifest.Auth{Type: "tongmun"}
	for _, tc := range []struct {
		name    string
		auth    *manifest.Auth
		headers *manifest.SecurityHeaders
		want    string
	}{
		{"no auth", nil, nil, "no-referrer"},
		{"jwt bearer", &manifest.Auth{Type: "jwt", Mode: "bearer"}, nil, "no-referrer"},
		{"jwt cookie", &manifest.Auth{Type: "jwt", Mode: "cookie"}, nil, "no-referrer"},
		{"jwt, set", &manifest.Auth{Type: "jwt"}, &manifest.SecurityHeaders{ReferrerPolicy: "origin"}, "origin"},
		{"tongmun", tongmun, nil, "same-origin"},
		{"tongmun, another header set", tongmun, &manifest.SecurityHeaders{XFrameOptions: "SAMEORIGIN"}, "same-origin"},
		{"tongmun, set", tongmun, &manifest.SecurityHeaders{ReferrerPolicy: "no-referrer"}, "no-referrer"},
		{"tongmun, disabled", tongmun, &manifest.SecurityHeaders{Enabled: &off}, ""},
	} {
		m := &manifest.Manifest{}
		m.Backend.Auth, m.Backend.SecurityHeaders = tc.auth, tc.headers
		if got := policyFor(m).Headers["Referrer-Policy"]; got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}
