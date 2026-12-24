//ff:func feature=features type=test control=sequence
//ff:what undefinedNext — 상태 순서로 선언되지 않은 다음 상태를 찾고, 선언된 상태·종료 상태·빈 항목은 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestUndefinedNext(t *testing.T) {
	tb := Table{States: []State{{Name: "판매중", Next: []string{"예약중", "삭제됨"}}, {Name: "예약중", Next: []string{"", "판매중", "완료"}}, {Name: "끝"}}}
	got := undefinedNext("posts", tb)
	expectFindings(t, got, "tables.posts.states.판매중[1]", "tables.posts.states.예약중[2]")
	if !strings.Contains(got[0].Message, `table "posts": state "판매중" moves to "삭제됨", which is not one of its states`) || !strings.Contains(got[1].Advice, `Declare "완료" as a state`) {
		t.Errorf("finding: %+v", got)
	}
	expectFindings(t, undefinedNext("users", Table{}))
}
