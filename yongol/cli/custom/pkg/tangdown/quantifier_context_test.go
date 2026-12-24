//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what TestQuantifierContext — 모든·하나라도가 읽는 목록과 지역 변수를 구분한다
package tangdown

import "testing"

func TestQuantifierContext(t *testing.T) {
	for _, quantifier := range []string{"모든 `row` 이", "`row` 중 하나라도"} {
		src := flowDoc("Run", "## tangdown:규칙\n"+
			"- `있음` 은 {value: 맥락[\"row\"][\"value\"]} 을 기준으로 하는 `외부`.`IsNotEmpty` 쓰는 규칙이다\n\n"+
			"## tangdown:사안\n- `유효` 의 경우에\n  1. `있음` 은 일반 규칙이다\n"+
			"- `전체` 의 경우에\n  1. `검사` 는 맥락[\"rows\"] 의 "+quantifier+" `유효` 판정 쓰는 일반 규칙이다\n\n"+
			"## tangdown:업무\n- `Run` 을 한다면\n  1. `외부`.`Read` 해서 {result: 맥락[\"rows\"]} 에 쓴다\n  2. `전체` 이면 `외부`.`Write` 한다\n")
		d := mustDoc(t, "services/a/Run.md", KindFlow, src)
		if got := tg34ContextRoot(d); len(got) != 0 {
			t.Fatal(got)
		}
		if got := d.unreadOutputs(d.readKeys()); len(got) != 0 {
			t.Fatal(got)
		}
		if d.contextRoots()["unbound"] {
			t.Fatal("unbound name accepted")
		}
	}
}
