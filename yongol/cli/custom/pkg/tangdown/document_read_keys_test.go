//ff:func feature=tangdown type=test control=sequence
//ff:what Document.readKeys — 규칙 인자·근거, 필수, do 인자(객체 안까지)의 루트가 모이고, 출력 키만 쓴 키는 빠진다
package tangdown

import "testing"

func TestDocumentReadKeys(t *testing.T) {
	d := mustDoc(t, "services/a/Op.md", KindFlow, flowDoc("Op",
		"## tangdown:규칙\n- `있음` 은 {value: 맥락[\"posts\"]} 을 기준으로 하는 `외부`.`IsNotEmpty` 쓰는 규칙이다\n"+
			"- `잔액` 은 `orgs` 를 근거로 하는 `외부`.`IsZero` 쓰는 규칙이다\n\n"+
			"## tangdown:사안\n- `확인` 의 경우에\n  1. `있음` 은 일반 규칙이다\n\n"+
			"## tangdown:업무\n- `Op` 를 한다면\n  1. `current-claim` 은 필수다\n"+
			"  2. {payload: {id: 맥락[\"users\"][\"id\"]}} 로 `외부`.`Run` 해서 {result: 맥락[\"written\"]} 에 쓴다\n"))
	got := d.readKeys()
	for _, k := range []string{"posts", "orgs", "current-claim", "users"} {
		if !got[k] {
			t.Errorf("%s not read: %v", k, got)
		}
	}
	if got["written"] {
		t.Errorf("output key read: %v", got)
	}
}
