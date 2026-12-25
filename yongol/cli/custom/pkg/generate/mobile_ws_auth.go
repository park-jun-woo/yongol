//ff:func feature=generate type=parser control=iteration dimension=1
//ff:what mobileWSAuth — wss 서버의 인증 대안 가운데 모바일이 쓸 첫째(bearer나 X509). 대안이 없으면 공개라 빈 문자열, 쓸 것이 없으면 오류
package generate

import "github.com/park-jun-woo/yongol/pkg/asyncapi"

// mobileWSAuth returns how the app authenticates to s: the first
// alternative of its security that is a bearer token or a client
// certificate, "" when s is public.
func mobileWSAuth(s asyncapi.Server) (string, error) {
	if len(s.Security) == 0 {
		return "", nil
	}
	for _, scheme := range s.Security {
		if scheme.Type == "X509" {
			return "X509", nil
		}
		if scheme.Type == "http" && scheme.Scheme == "bearer" {
			return "bearer", nil
		}
	}
	return "", mobileRefused(s.SecurityPos, "the server %s takes neither a bearer token nor a client certificate; API keys are not supported", s.Key)
}
