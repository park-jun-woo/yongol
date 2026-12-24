//ff:func feature=tangdown type=test control=sequence
//ff:what CheckDocument — 문서 자체 구문을 제한하지 않고 서비스 경계만 확인한다
package tangdown

import (
	"testing"
)

func TestCheckDocument(t *testing.T) {
	failed, _ := Parse("p/Op.md", []byte("# x\n\n## tangdown:Subject\n- this document is `Op` of `p`\n"), KindFlow, "ko")
	if got := CheckDocument(failed); got != nil {
		t.Errorf("failed parse = %+v", got)
	}
	d := mustDoc(t, "p/Other.md", KindFlow, flowDoc("Op", "## tangdown:규칙\n- `진행` 은 {value: 맥락[\"current-claim\"]} 을 기준으로 하는 `외부`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n\n## tangdown:내부\n- 매 1초마다, `가` 까지\n  1. `가` 이면 `외부`.`Run` 한다\n"))
	got := CheckDocument(d)
	if len(got) != 0 {
		t.Fatalf("unexpected document restrictions: %v", got)
	}
	d.servicesRoot = "services"
	d.Path = "services/nested/Other.md"
	d.AST.Sees[0].Package = "../common"
	if got := CheckDocument(d); len(got) != 0 {
		t.Fatal(got)
	}
	d.AST.Sees[0].Package = "../../outside"
	if got := CheckDocument(d); len(got) != 1 || got[0].Code != CodeSeePath {
		t.Fatal(got)
	}
}
