//ff:func feature=manifest type=helper control=selection
//ff:what miIssuerProblem — oidc.issuer의 문제를 설명한다(없으면 빈 문자열): https 절대 주소이고 사용자 정보·query·fragment가 없어야 하며, http는 루프백 호스트만
package manifest

import (
	"net/netip"
	"net/url"
	"strings"
)

// miIssuerProblem describes what is wrong with an issuer, or "" if it is
// fine. Plain http is accepted on a loopback host only, for a provider of
// a local test. The value is not repeated: it may hold credentials.
func miIssuerProblem(issuer string) string {
	u, err := url.Parse(issuer)
	switch {
	case issuer == "":
		return "is missing"
	case err != nil || u.Hostname() == "":
		return "is not an absolute https URL"
	case u.User != nil || strings.ContainsAny(issuer, "?#"):
		return "must not hold a user, a query or a fragment"
	case u.Scheme == "https":
		return ""
	}
	ip, err := netip.ParseAddr(u.Hostname())
	if u.Scheme == "http" && (u.Hostname() == "localhost" || err == nil && ip.IsLoopback()) {
		return ""
	}
	return "is not an absolute https URL (http only on a loopback host)"
}
