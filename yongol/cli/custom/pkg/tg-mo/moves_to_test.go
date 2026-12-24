//ff:func feature=tgmo type=test control=sequence
//ff:what movesTo — 테이블마다 도착 상태를 한 번씩, 적힌 순서로
package tgmo

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestMovesTo(t *testing.T) {
	got := movesTo([]tangdown.CheckRef{{Table: "w", To: "active"}, {Table: "w", To: "active"}, {Table: "w", To: "ended"}, {Table: "u", To: "gone"}})
	if len(got) != 2 || !slices.Equal(got["w"], []string{"active", "ended"}) || !slices.Equal(got["u"], []string{"gone"}) {
		t.Fatalf("got %v", got)
	}
}
