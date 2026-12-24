//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestCheckAsyncRoutes — 두 app의 ws 서버가 같은 경로를 열면 AAV-014, route_prefix가 다르면 깨끗하다
package cli

import (
	"maps"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestCheckAsyncRoutes(t *testing.T) {
	specs := maps.Clone(asyncSpecs)
	for name, src := range asyncSpecs {
		if rest, ok := strings.CutPrefix(name, "relay/"); ok && !strings.Contains(name, "opencli") && !strings.Contains(name, "Serve") {
			specs["other/"+rest] = strings.Replace(src, "      - {op: Serve, path: relay serve, desc: 서버를 띄운다}\n", "", 1)
		}
	}
	if got := codesText(checkAll(yongol.ParseAll(writeTree(t, specs)), "")); strings.Count(got, "AAV-014") != 1 {
		t.Errorf("same path: %s", got)
	}
	specs["manifest.yaml"] += "other:\n  route_prefix: /other\n"
	if got := codesText(checkAll(yongol.ParseAll(writeTree(t, specs)), "")); strings.Contains(got, "AAV-014") {
		t.Errorf("different prefixes: %s", got)
	}
}
