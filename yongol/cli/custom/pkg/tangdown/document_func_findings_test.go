//ff:func feature=tangdown type=test control=sequence
//ff:what Document.funcFindings — 그 패키지 참조 가운데 Funcs에 없는 이름·종류가 다른 사용과 do 인자·출력 이름의 Usage 어김을 찾고 다른 패키지·종류 미상·맞는 사용은 넘긴다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestDocumentFuncFindings(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+ // 15
		"- `확인` 은 `결제`.`Ok` 쓰는 규칙이다\n"+ // 16
		"- `높음` 은 {value: 맥락[\"request\"][\"score\"], target: 1} 을 기준으로 하는 `외부`.`IsGreaterThan` 쓰는 규칙이다\n"+ // 17
		"- `틀림` 은 `결제`.`Charge` 쓰는 규칙이다\n"+ // 18
		"- `아무` 는 `결제`.`Any` 쓰는 규칙이다\n"+ // 19
		"- `외부 확인` 은 `외부`.`Nope` 쓰는 규칙이다\n\n"+ // 20
		"## tangdown:사안\n"+ // 22
		"- `단계` 의 경우에\n"+ // 23
		"  1. `확인` 은 일반 규칙이다\n\n"+ // 24
		"## tangdown:업무\n"+ // 26
		"- `Run` 을 한다면\n"+ // 27
		"  1. `단계` 이면 {amount: 맥락[\"request\"][\"amount\"], bad: \"x\"} 로 `결제`.`Charge` 해서 {receipt: 맥락[\"pay\"]} 에 쓴다\n"+ // 28
		"  2. `단계` 이면 `결제`.`Missing` 한다\n"+ // 29
		"  3. `단계` 이면 {bad: \"x\"} 로 `외부`.`Log` 한다\n") // 30
	funcs := []custom.Func{
		{Name: "Ok", Kind: custom.KindRule, UsageKnown: true},
		{Name: "Charge", Kind: custom.KindDo, In: []string{"amount"}, Out: []string{"receipt"}, UsageKnown: true},
		{Name: "Any"},
	}
	got := mustDoc(t, "services/x/Run.md", KindFlow, src).funcFindings("internal/pay", funcs)
	expectLines(t, got, 18, 29, 28)
	ruleMessage(t, got, "결제.Charge is a do function in Funcs, used as rule", "결제.Missing is not in the Funcs registry of internal/pay", `argument "bad" of 결제.Charge is not an in: name`)
}
