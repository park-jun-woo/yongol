//ff:func feature=features type=test control=sequence
//ff:what mergeTables — 처음 테이블이면 맵을 만들어 더하고, 이미 있으면 FTP-005(첫 정의의 파일:줄)로 알리고 버린 키로 돌려준다
package features

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMergeTables(t *testing.T) {
	doc := &Document{Source: &Source{File: "dir", Positions: map[string]diagnostic.Pos{}}}
	first, _ := Parse("a.yaml", []byte("tables:\n  posts: {name: 글}\n"))
	dups, diags := mergeTables(doc, first)
	if len(dups) != 0 || len(diags) != 0 || doc.Tables["posts"].Name != "글" {
		t.Fatalf("first: %v %v %+v", dups, diags, doc.Tables)
	}
	doc.Source.Positions["tables.posts"] = first.Source.At("tables.posts")
	second, _ := Parse("b.yaml", []byte("tables:\n  users: {name: 사용자}\n  posts: {name: 판매글}\n"))
	dups, diags = mergeTables(doc, second)
	expectDiags(t, diags, "FTP-005 3:3")
	if !dups["posts"] || dups["users"] || doc.Tables["posts"].Name != "글" || doc.Tables["users"].Name != "사용자" {
		t.Errorf("second: %v %+v", dups, doc.Tables)
	}
	if !strings.Contains(diags[0].Message, `table "posts" is defined twice (first at a.yaml:2)`) || diags[0].Advice == "" {
		t.Errorf("message: %+v", diags[0])
	}
}
