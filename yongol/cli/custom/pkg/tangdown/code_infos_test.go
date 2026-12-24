//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what CodeInfos — codes.yaml이 생성물과 같고, 코드가 규격·접두사·번호 오름차순을 지키며 살아 있는 코드는 규칙 표·상수 집합과 같고(은퇴 코드는 번호만 차지하고), 패키지가 살아 있는 코드를 모두 쓰며, P 예시가 실제로 그 코드를 낸다
package tangdown

import (
	"os"
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfos(t *testing.T) {
	infos := CodeInfos()
	gen, err := os.ReadFile("codes_gen.go")
	if err != nil || string(diagnostic.GenerateCodes("tangdown", infos)) != string(gen) {
		t.Fatalf("codes_gen.go is stale (regenerate with diagnostic.GenerateCodes): %v", err)
	}
	for _, e := range diagnostic.CheckCodeUse(infos, ".") {
		t.Error(e)
	}
	want := map[string]bool{CodeRead: true, CodeLayout: true, CodeNotTangdown: true, CodeTangdownCodec: true, CodeSeePath: true, CodeFuncs: true, CodeOpDocument: true, CodeHandlerRoot: true, CodeHandlerResponse: true, CodeMessageField: true, CodePublishSpec: true, CodeStateEdges: true, CodeUnusedTransition: true, CodeDroppedOutput: true, CodeUnusedCase: true}
	// Order: YG by kind letter P, V, L and number (tangdown's own TG codes
	// are not listed: tangdown explains them),
	// Codes increase within each group. Gaps preserve existing identifiers.
	order, previous, retired := "", map[string]string{}, 0
	for _, c := range infos {
		if c.Retired {
			retired++
		}
		if err := diagnostic.CheckCode(c.Code, c.Level); err != nil || want[c.Code] == c.Retired || !c.Retired && c.Fix == "" {
			t.Errorf("code %s: err %v, in rule table or constants %v, retired %v, fix %q", c.Code, err, want[c.Code], c.Retired, c.Fix)
		}
		delete(want, c.Code)
		head := c.Code[:3]
		order += head[:2] + string(c.Code[2]) + " "
		if c.Code[:2] == "YG" && c.Code <= previous[head] {
			t.Errorf("code %s out of order after %s", c.Code, previous[head])
		}
		previous[head] = c.Code
	}
	if len(infos) != 50 || retired != 35 || len(want) != 0 || !strings.HasPrefix(order, "YGP YGP YGP YGP YGV") || strings.Contains(order, "YGV YGP") || strings.Contains(order, "TG") {
		t.Errorf("%d codes (want 50), %d retired (want 35), missing %v, order %s", len(infos), retired, want, order)
	}
	_, notTangdown := Parse("services/x/Login.md", []byte(infos[2].Example.Bad), KindFlow, "ko")
	_, diags := Parse("services/x/Login.md", []byte(infos[2].Example.Good), KindFlow, "ko")
	if len(notTangdown) != 1 || notTangdown[0].Code != CodeNotTangdown || len(diags) == 0 || !strings.HasPrefix(diags[0].Code, "TGP-") {
		t.Errorf("examples: %v, %v", notTangdown, diags)
	}
}
