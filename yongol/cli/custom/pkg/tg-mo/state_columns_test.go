//ff:func feature=tgmo type=test control=sequence
//ff:what stateColumns — 테이블마다 열을 적은 첫 전이의 상태 열, 열 없는 전이는 건너뜀
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestStateColumns(t *testing.T) {
	got := stateColumns([]tangdown.Transition{{Table: "posts"}, {Table: "posts", Column: "status"}, {Table: "posts", Column: "phase"}, {Table: "users"}})
	if len(got) != 1 || got["posts"] != "status" {
		t.Fatalf("got %v", got)
	}
}
