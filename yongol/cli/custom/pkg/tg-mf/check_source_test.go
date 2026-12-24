//ff:func feature=tgmf type=test-helper control=iteration dimension=1
//ff:what checkSource — codes.yaml 예시를 파일로 나눠 manifest·TANGDOWN 문서로 파싱하고 Check한다(manifest.yaml은 manifest, services/… 는 TANGDOWN)
package tgmf

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource parses the files of an example (splitSource) by path:
// manifest.yaml is the manifest, a file under services/ a TANGDOWN document
// (parseDoc). It runs Check on the result.
func checkSource(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	set := &tangdown.Set{}
	var m *manifest.Manifest
	for _, f := range splitSource(t, src) {
		if f[0] == "manifest.yaml" {
			m = parseManifest(t, f[1]).Manifest
			continue
		}
		set.Docs = append(set.Docs, parseDoc(t, f[0], f[1]))
	}
	return Check(set, m, nil)
}
