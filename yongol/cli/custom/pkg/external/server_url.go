//ff:func feature=external type=util control=sequence
//ff:what serverURL — 기본 주소: 첫 server의 URL(변수는 기본값으로). 상대 주소는 원본이 URL일 때만 그에 맞춰 풀고, 아니면 ""
package external

import (
	"net/url"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// serverURL is the default base address of the generated client: the URL
// of the document's first server, each {variable} replaced by its default.
// A relative URL is resolved against source when source is an http(s)
// URL, as OpenAPI says; otherwise, or with no server, it is "" and every
// call needs base-url-env. Servers of a path or an operation are not used.
func serverURL(doc *openapi3.T, source string) string {
	if len(doc.Servers) == 0 || doc.Servers[0] == nil {
		return ""
	}
	s := doc.Servers[0]
	raw := s.URL
	for name, v := range s.Variables {
		if v != nil {
			raw = strings.ReplaceAll(raw, "{"+name+"}", v.Default)
		}
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return ""
	}
	if u.IsAbs() && u.Host != "" {
		return strings.TrimRight(u.String(), "/")
	}
	base, err := url.Parse(source)
	if err != nil || !base.IsAbs() || (base.Scheme != "http" && base.Scheme != "https") {
		return ""
	}
	return strings.TrimRight(base.ResolveReference(u).String(), "/")
}
