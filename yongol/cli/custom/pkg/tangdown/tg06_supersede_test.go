//ff:func feature=tangdown type=test control=sequence
//ff:what tg06Supersede — `배제한다` 간선과 `순서로 배제한다` 사슬(한 번만)을 찾는다
package tangdown

import "testing"

func TestTg06Supersede(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+
		"- `가` 는 `외부`.`Always` 쓰는 규칙이다\n"+ // 16
		"- `나` 는 `외부`.`Always` 쓰는 규칙이다\n"+ // 17
		"- `다` 는 `외부`.`Always` 쓰는 규칙이다\n\n"+ // 18
		"## tangdown:사안\n"+ // 20
		"- `단계` 의 경우에\n"+ // 21
		"  1. `가` 는 일반 규칙이다\n"+ // 22
		"  2. `나` 는 일반 규칙이다\n"+ // 23
		"  3. `다` 는 일반 규칙이다\n"+ // 24
		"  4. `가` 이면 `나` 배제한다\n"+ // 25
		"  5. `가` > `나` > `다` 순서로 배제한다\n") // 26
	got := tg06Supersede(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 25, 26)
	ruleMessage(t, got, "supersede (배제한다)", "supersede (배제한다)")
	ruleClean(t, tg06Supersede)
}
