//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what hasBody — 요청이 본문을 보내면(본문, [Form], [Multipart]) 참
package huoa

import "github.com/park-jun-woo/yongol/pkg/hurl"

// hasBody reports whether r sends a body: a written body, a [Form] or a
// [Multipart] section.
func hasBody(r hurl.Request) bool {
	if r.Body != nil {
		return true
	}
	for _, s := range r.Sections {
		if s.Kind == hurl.SectionForm || s.Kind == hurl.SectionMultipart {
			return true
		}
	}
	return false
}
