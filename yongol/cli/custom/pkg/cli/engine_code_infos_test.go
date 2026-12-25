//ff:func feature=cli type=test control=iteration dimension=1
//ff:what engineCodeInfos — TGV-027을 원인·예시·고치는 법과 함께 찾고, 잘못된 예는 엔진이 실제로 TGV-027을 내며 고친 예는 진단이 없다
package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestEngineCodeInfos(t *testing.T) {
	s, c := findCode(diag.CodeCycle)
	if s != &engineCode || c.Code != "TGV-027" || c.Explain == "" || c.Fix == "" {
		t.Fatalf("TGV-027: %v %v", s, c)
	}
	head := "# 전달\n\n## tangdown:주제\n- 이 문서는 `delivery` 의 `DeliveryChecks` 이다\n\n## tangdown:참조\n- `expression` 은 `tangstd/expression` 에서 참조한다\n\n"
	for _, e := range []struct{ body, want string }{{c.Example.Bad, "TGV-027"}, {c.Example.Good, ""}} {
		specs := writeTree(t, map[string]string{filepath.Join("services", "delivery", "DeliveryChecks.md"): head + e.body})
		set, diags := tangdown.ParseDir(specs, "ko")
		if len(diags) != 0 || len(set.Docs) != 1 {
			t.Fatalf("parse: %d docs, %v", len(set.Docs), diags)
		}
		if got := codesText(tangdown.Check(set)); strings.TrimSpace(got) != e.want {
			t.Errorf("codes %q, want %q in\n%s", got, e.want, e.body)
		}
	}
}
