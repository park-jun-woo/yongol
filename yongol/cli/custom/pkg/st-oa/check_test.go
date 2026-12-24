//ff:func feature=stoa type=test control=sequence
//ff:what Check — app마다 같은 app 문서와 비교하고, 짝 없는 app은 건너뛰며, 진단은 위치 순·validate·check 수준
package stoa

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheck(t *testing.T) {
	site, _ := parseSite(t, `<main data-route="/posts/:ID">
  <section data-fetch="GetPost" data-in='{id: ctx["route"]["ID"]}' data-out='ctx["post"]'></section>
  <section data-fetch="ListPost" data-in='{status: "open"}' data-out='ctx["posts"]'></section>
</main>
`)
	doc := parseAPI(t, fixtureAPI)
	d := Check(map[string]*stml.Site{"admin": site, "public": site, "off": nil}, map[string]*openapi.Document{"admin": doc, "off": doc})
	if len(d) != 1 {
		t.Fatalf("%v", d)
	}
	if d[0].Code != CodeSTOAV010 || d[0].Line != 3 || d[0].Level != diagnostic.LevelCheck || d[0].Phase != diagnostic.PhaseValidate || !strings.HasSuffix(d[0].File, "page.html") {
		t.Fatalf("check: %v", d[0])
	}
	if d := Check(nil, map[string]*openapi.Document{"admin": doc}); d != nil {
		t.Fatalf("no site: %v", d)
	}
}
