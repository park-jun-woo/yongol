//ff:func feature=openapi type=parser control=sequence
//ff:what newLoader — 위치를 기록하고 로컬 파일 $ref만 읽는(읽은 원문은 srcs에 적는) kin-openapi 로더
package openapi

import (
	"net/url"

	"github.com/getkin/kin-openapi/openapi3"
)

// newLoader returns a loader that records the origin of every element and
// resolves external $refs from local files only. A remote (http) $ref is a
// load error rather than a network fetch, so the result depends on the
// files alone. Every file it reads is recorded in srcs (see readLocalFile).
func newLoader(srcs map[string][]byte) *openapi3.Loader {
	l := openapi3.NewLoader()
	l.IncludeOrigin = true
	l.IsExternalRefsAllowed = true
	l.ReadFromURIFunc = func(l *openapi3.Loader, location *url.URL) ([]byte, error) {
		return readLocalFile(srcs, l, location)
	}
	return l
}
