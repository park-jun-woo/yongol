//ff:func feature=tgmo type=test control=sequence
//ff:what transitionKeys — 전이마다 (테이블, "A → B") 키 하나
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestTransitionKeys(t *testing.T) {
	got := transitionKeys([]tangdown.Transition{{Table: "posts", From: "draft", To: "published"}, {Table: "users", Column: "status", From: "active", To: "withdrawn"}})
	if len(got) != 2 || !got[transitionKey("posts", "draft → published")] || !got[transitionKey("users", "active → withdrawn")] {
		t.Fatalf("got %v", got)
	}
}
