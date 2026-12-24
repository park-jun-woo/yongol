//ff:func feature=opencli type=test control=sequence
//ff:what checkReads — 명령별 주입과 위치 인자·옵션의 참조 범위
package opencli

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"testing"
)

func TestCheckReads(t *testing.T) {
	refs := []tangdown.Reference{
		{Kind: tangdown.KindFlow, Doc: "Check", Steps: []string{"request", "catalog"}},
		{Kind: tangdown.KindFlow, Doc: "Other", Steps: []string{"request", "catalog"}},
		{Kind: tangdown.KindFlow, Doc: "Check", Steps: []string{"query", "path"}},
		{Kind: tangdown.KindFlow, Doc: "Check", Steps: []string{"request", "path"}},
		{Kind: tangdown.KindFlow, Doc: "Check", Steps: []string{"query", "json"}},
		{Kind: tangdown.KindFlow, Doc: "Check", Steps: []string{"request", "json"}},
		{Kind: tangdown.KindFlow, Doc: "Check", Steps: []string{"request", "typo"}},
	}
	keys := map[string]map[string]string{"Check": {"path": "argument", "json": "flag"}, "Other": {}}
	ds := checkReads(refs, keys, map[string]bool{"Check": true}, nil, "sample help")
	if len(ds) != 3 || ds[0].OperationID != "Other" || ds[1].OperationID != "Check" {
		t.Fatal(ds)
	}
}

//ff:func feature=opencli type=test control=sequence
//ff:what TestHelpParserInput — 루트 도움말의 파서 입력은 request 전용이며 다른 명령의 동명 옵션은 그대로 읽는다
func TestHelpParserInput(t *testing.T) {
	refs := []tangdown.Reference{
		{Kind: tangdown.KindFlow, Doc: "Help", Steps: []string{"request", "usage-error"}},
		{Kind: tangdown.KindFlow, Doc: "Help", Steps: []string{"query", "usage-error"}},
		{Kind: tangdown.KindFlow, Doc: "Other", Steps: []string{"request", "usage-error"}},
		{Kind: tangdown.KindFlow, Doc: "Named", Steps: []string{"query", "usage-error"}},
	}
	keys := map[string]map[string]string{"Help": {}, "Other": {}, "Named": {"usage-error": "flag"}}
	cmds := map[string]string{"Help": "sample help", "Other": "sample other", "Named": "sample named"}
	for _, kind := range []string{"", "flag"} {
		keys["Help"]["usage-error"] = kind
		ds := checkReads(refs, keys, nil, cmds, "sample help")
		if len(ds) != 2 || ds[0].OperationID != "Help" || ds[1].OperationID != "Other" {
			t.Fatal(ds)
		}
	}
}
