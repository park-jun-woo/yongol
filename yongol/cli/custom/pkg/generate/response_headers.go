//ff:func feature=generate type=util control=iteration dimension=1
//ff:what responseHeaders — 보안 헤더를 정렬된 고정값으로 만든다. Referrer-Policy의 기본값은 통문의 헤더 인증이면 same-origin, 아니면 no-referrer다
package generate

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// responseHeaders is what every HTTP response of m's server carries. Behind
// Tongmun the default Referrer-Policy is same-origin: under no-referrer a
// browser sends "Origin: null" with a same-origin form POST, which Tongmun
// refuses.
func responseHeaders(m *manifest.Manifest) map[string]string {
	s := m.Backend.SecurityHeaders
	if s == nil {
		s = &manifest.SecurityHeaders{}
	}
	if s.Enabled != nil && !*s.Enabled {
		return nil
	}
	h := map[string]string{"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Referrer-Policy": "no-referrer"}
	if isTongmun(m) {
		h["Referrer-Policy"] = "same-origin"
	}
	if s.XFrameOptions != "" {
		h["X-Frame-Options"] = s.XFrameOptions
	}
	if s.ReferrerPolicy != "" {
		h["Referrer-Policy"] = s.ReferrerPolicy
	}
	if t := s.HSTS; t != nil {
		v := "max-age=" + strconv.Itoa(t.MaxAge)
		if t.IncludeSubDomains != nil && *t.IncludeSubDomains {
			v += "; includeSubDomains"
		}
		if t.Preload != nil && *t.Preload {
			v += "; preload"
		}
		h["Strict-Transport-Security"] = v
	} else if s.Profile == "production" {
		h["Strict-Transport-Security"] = "max-age=31536000"
	}
	if c := s.CSP; c != nil && (c.Enabled == nil || *c.Enabled) {
		name := "Content-Security-Policy"
		if c.ReportOnly != nil && *c.ReportOnly {
			name += "-Report-Only"
		}
		parts := []string{}
		for _, k := range slices.Sorted(maps.Keys(c.Directives)) {
			parts = append(parts, strings.TrimSpace(k+" "+strings.Join(c.Directives[k], " ")))
		}
		if len(parts) == 0 {
			parts = append(parts, "default-src 'none'")
		}
		h[name] = strings.Join(parts, "; ")
	}
	parts := []string{}
	for _, k := range slices.Sorted(maps.Keys(s.PermissionsPolicy)) {
		parts = append(parts, k+"=("+strings.Join(s.PermissionsPolicy[k], " ")+")")
	}
	if len(parts) > 0 {
		h["Permissions-Policy"] = strings.Join(parts, ", ")
	}
	return h
}
