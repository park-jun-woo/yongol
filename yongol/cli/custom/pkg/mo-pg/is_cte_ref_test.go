//ff:func feature=mopg type=test control=sequence
//ff:what isCTERef — 한정 없는 WITH 멤버 이름만
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestIsCTERef(t *testing.T) {
	ctes := map[string]bool{"recent": true}
	if !isCTERef(schema.TableRef{Name: "recent"}, ctes) {
		t.Error("member")
	}
	if isCTERef(schema.TableRef{Schema: "public", Name: "recent"}, ctes) || isCTERef(schema.TableRef{Name: "posts"}, ctes) {
		t.Error("table")
	}
}
