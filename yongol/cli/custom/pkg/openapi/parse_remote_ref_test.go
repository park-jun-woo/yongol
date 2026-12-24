//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what Parse 원격 $ref — 패키지 밖으로 error가 아니라 OAP-003 진단(적재 단계·check)으로 나오고, 우리 문구와 kin-openapi 원래 오류 문구가 모두 남는다
package openapi

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseRemoteRef(t *testing.T) {
	src := strings.Replace(validDoc, "'#/components/schemas/User'", "'https://example.com/u.yaml#/User'", 1)
	doc, ds := Parse("api.yaml", []byte(src))
	if doc.T != nil || len(ds) != 1 {
		t.Fatalf("T=%v diags=%v", doc.T, ds)
	}
	d := ds[0]
	if d.Code != CodeRef || d.Phase != diagnostic.PhaseParse || d.Level != diagnostic.LevelCheck || d.Line != 22 || d.Col != 17 {
		t.Errorf("diagnostic: %+v", d)
	}
	for _, part := range []string{`"https://example.com/u.yaml#/User"`, `reference "https://example.com/u.yaml": only local files are read`, "unsupported URI"} {
		if !strings.Contains(d.Message, part) {
			t.Errorf("message %q lacks %q", d.Message, part)
		}
	}
}
