//ff:func feature=generate type=util control=iteration dimension=1
//ff:what tongmunFor — backend.auth.type이 tongmun이면 헤더 인증의 값, 아니면 nil
package generate

import (
	"sort"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// tongmunFor returns the values of the header authentication of a server
// behind Tongmun, nil unless m says backend.auth.type: tongmun. docs are the
// OpenAPI documents of every app.
func tongmunFor(m *manifest.Manifest, docs []*openapi3.T) *tongmunData {
	if !isTongmun(m) {
		return nil
	}
	d := &tongmunData{}
	for _, doc := range docs {
		d.ServicesOps = append(d.ServicesOps, tongmunServicesOps(doc)...)
	}
	sort.Strings(d.ServicesOps)
	return d
}
