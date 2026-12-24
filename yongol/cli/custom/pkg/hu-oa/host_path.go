//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what hostPath — URL이 {{host}}로 시작하면 그 뒤의 경로("?"·"#" 앞, 자리표시자는 {{이름}})와 참
package huoa

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/hurl"
)

// hostPath returns the path of a URL that starts with the placeholder
// {{host}}: the rest of the URL up to "?" or "#", each placeholder written
// back as {{name}}. A URL that starts otherwise is not a call of the
// generated API (false).
func hostPath(u hurl.Template) (string, bool) {
	if len(u.Parts) == 0 || u.Parts[0].Placeholder == nil || u.Parts[0].Placeholder.Name != "host" {
		return "", false
	}
	var b strings.Builder
	for _, p := range u.Parts[1:] {
		if p.Placeholder != nil {
			b.WriteString("{{" + p.Placeholder.Name + "}}")
			continue
		}
		b.WriteString(p.Text)
	}
	path, _, _ := strings.Cut(b.String(), "#")
	path, _, _ = strings.Cut(path, "?")
	return path, true
}
