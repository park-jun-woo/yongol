//ff:func feature=tgpg type=test control=sequence
//ff:what TGPGV-001 — 어느 DB에도 없는 주제만, 주제 위치로
package tgpg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTgpgv001UnknownSubject(t *testing.T) {
	at := diagnostic.Pos{File: "services/post.md", Line: 4, Col: 22}
	in := &input{Subjects: []subject{{Name: "posts"}, {Name: "post", Pos: at}}, Tables: map[string][]schema.Table{"posts": {{Name: "posts"}}}}
	got := tgpgv001UnknownSubject(in)
	if len(got) != 1 || got[0].Pos != at || got[0].Message != "resource document subject post is no table that the DDL of any database creates" {
		t.Fatalf("fire: %+v", got)
	}
	in.Subjects = in.Subjects[:1]
	if got := tgpgv001UnknownSubject(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
