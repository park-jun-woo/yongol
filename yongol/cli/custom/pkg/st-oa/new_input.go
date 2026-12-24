//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what newInput — 사이트와 OpenAPI 문서가 둘 다 있는 app마다(이름 순) op와 사이트 요소·계약을 모은다
package stoa

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// newInput gathers the rule input. An app is compared only when it has
// both a site and a loaded OpenAPI document (T not nil); the site of an
// app calls the document of the same app.
func newInput(sites map[string]*stml.Site, apis map[string]*openapi.Document) *input {
	in := &input{Ops: map[opKey]operation{}, Docs: map[string]*openapi.Document{}}
	for _, a := range slices.Sorted(maps.Keys(sites)) {
		doc := apis[a]
		if sites[a] == nil || doc == nil || doc.T == nil {
			continue
		}
		in.Docs[a] = doc
		addOperations(in, a, doc)
		collectSite(in, a, sites[a])
	}
	return in
}
