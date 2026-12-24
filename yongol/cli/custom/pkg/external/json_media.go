//ff:func feature=external type=util control=iteration dimension=1
//ff:what jsonMedia — content에서 JSON 미디어(application/json, 아니면 이름순 첫 */*+json·*/*json)
package external

import (
	"sort"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// jsonMedia is the JSON media type of content: application/json, else the
// first (by name) whose type ends in +json or json (application/problem+json,
// text/json); nil when content has none. Parameters after ';' are ignored.
func jsonMedia(content openapi3.Content) *openapi3.MediaType {
	names := make([]string, 0, len(content))
	for name := range content {
		names = append(names, name)
	}
	sort.Strings(names)
	var found *openapi3.MediaType
	for _, name := range names {
		t := strings.ToLower(strings.TrimSpace(strings.SplitN(name, ";", 2)[0]))
		if t == "application/json" {
			return content[name]
		}
		if found == nil && strings.HasSuffix(t, "json") {
			found = content[name]
		}
	}
	return found
}
