//ff:func feature=tgmo type=test control=sequence
//ff:what newCaseScope — 파싱된 문서만 폴더별로
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestNewCaseScope(t *testing.T) {
	doc := parseDoc(t, "services/post/GetPost.md", flowSource("`response`.`NoContent` 한다"))
	cs := newCaseScope(&tangdown.Set{Docs: []*tangdown.Document{doc, {Path: "services/post/Bad.md"}}})
	if len(cs) != 1 || len(cs["services/post"]) != 1 {
		t.Fatalf("scope: %+v", cs)
	}
}
