//ff:func feature=tgmo type=test control=sequence
//ff:what markJudged — 결과를 쓰는 모델 do만, 뒤의 거절이 판정하면 Judged
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestMarkJudged(t *testing.T) {
	cs, d := scopeFixture(t,
		"{id: 맥락[\"request\"][\"id\"]} 로 `모델`.`PostFind` 해서 {result: 맥락[\"posts\"]} 에 쓴다",
		"{id: 맥락[\"request\"][\"id\"]} 로 `모델`.`TagFind` 해서 {result: 맥락[\"tags\"]} 에 쓴다",
		"`공유` 이 아니면 {code: 404, message: \"x\"} 로 `error`.`Response` 한다")
	calls := docCalls(d.AST, map[string]*schema.Query{})
	markJudged(cs, d, calls)
	if len(calls) != 3 || !calls[0].Judged || calls[1].Judged || calls[2].Judged {
		t.Fatalf("calls: %+v", calls)
	}
}
