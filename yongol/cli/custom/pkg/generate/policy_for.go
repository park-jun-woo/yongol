//ff:func feature=generate type=util control=iteration dimension=1
//ff:what policyFor — 검증된 HTTP 크기와 인증 기본값을 서버 설정으로 변환
package generate

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"net/http"
)

func policyFor(m *manifest.Manifest) httpPolicy {
	p := httpPolicy{Body: 8 << 20, Multipart: 32 << 20, Header: 1 << 20, Overrides: map[string][2]int64{}, Headers: responseHeaders(m.Backend.SecurityHeaders), Cookie: "__Host-csrf", TokenHeader: "X-CSRF-Token", Exempt: map[string]bool{}}
	size := func(s string, def int64) int64 {
		if s == "" {
			return def
		}
		n, _ := httpSize(s)
		return n
	}
	if h := m.Backend.HTTP; h != nil {
		p.Body = size(h.BodyLimit, p.Body)
		p.Multipart = size(h.MultipartLimit, p.Body)
		if h.BodyLimit == "" && h.MultipartLimit == "" {
			p.Multipart = 32 << 20
		}
		p.Header = size(h.HeaderLimit, p.Header)
		for op, o := range h.Overrides {
			if o != nil {
				b := size(o.BodyLimit, p.Body)
				multi := p.Multipart
				if o.BodyLimit != "" {
					multi = b
				}
				p.Overrides[op] = [2]int64{b, size(o.MultipartLimit, multi)}
			}
		}
	}
	e := manifest.Resolve(m)
	if a := m.Backend.Auth; a != nil {
		p.CSRF = e.CSRF && (e.AuthMode == "cookie" || e.AuthMode == "hybrid")
		p.SameSite = int(map[string]http.SameSite{"Lax": http.SameSiteLaxMode, "Strict": http.SameSiteStrictMode, "None": http.SameSiteNoneMode}[e.SameSite])
		if c := a.Cookie; c != nil {
			p.Access, p.Refresh = c.AccessName, c.RefreshName
		}
		if c := a.CSRF; c != nil {
			if c.CookieName != "" {
				p.Cookie = c.CookieName
			}
			if c.HeaderName != "" {
				p.TokenHeader = c.HeaderName
			}
			for _, s := range c.ExemptPaths {
				p.Exempt[s] = true
			}
			p.Age = c.MaxAge
		}
	}
	return p
}
