//ff:func feature=asyncapi type=test-helper control=iteration dimension=1
//ff:what exampleDiags — 코드 예시의 진단. "# yongol/<app>/api/asyncapi.yaml" 줄이 있으면 app마다 나눠 CheckApps까지
package asyncapi

import (
	"regexp"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

var appLine = regexp.MustCompile(`(?m)^# yongol/(\w+)/api/asyncapi\.yaml\n`)

func exampleDiags(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	heads := appLine.FindAllStringSubmatchIndex(src, -1)
	if heads == nil {
		_, ds := parse("api/asyncapi.yaml", []byte(src))
		return ds
	}
	docs := map[string]*Document{}
	var out []diagnostic.Diagnostic
	for i, h := range heads {
		end := len(src)
		if i+1 < len(heads) {
			end = heads[i+1][0]
		}
		app := src[h[2]:h[3]]
		doc, ds := parse("yongol/"+app+"/api/asyncapi.yaml", []byte(src[h[1]:end]))
		docs[app] = doc
		out = append(out, ds...)
	}
	return append(out, CheckApps(docs, nil)...)
}
