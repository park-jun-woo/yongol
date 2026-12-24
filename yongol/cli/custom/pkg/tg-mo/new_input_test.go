//ff:func feature=tgmo type=test control=sequence
//ff:what newInput — 파싱된 문서만, do 호출을 쿼리·업무 이름에 묶고 그 문서의 경로만, 쿼리별 DDL 테이블과 operation·클레임 꼴
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestNewInput(t *testing.T) {
	doc := parseDoc(t, "services/post/GetPost.md", flowSource("{id: 맥락[\"request\"][\"id\"]} 로 `모델`.`PostFind` 해서 {result: 맥락[\"posts\"]} 에 쓴다"))
	set := &tangdown.Set{Docs: []*tangdown.Document{doc, {Path: "services/post/Bad.md", Kind: tangdown.KindFlow}}}
	tables := map[string][]schema.Table{"main": {{Name: "posts"}}}
	claims := map[string]manifest.Claim{"UserID": {Key: "user_id", Type: "int64"}}
	in := newInput(set, map[string][]schema.Query{"main": {{Name: "PostFind"}}}, tables, nil, claims)
	if len(in.Docs) != 1 || in.Docs[0].Path != "services/post/GetPost.md" || len(in.Docs[0].Calls) != 1 || in.Docs[0].Calls[0].Query == nil || len(in.Docs[0].Refs) != 1 {
		t.Fatalf("input: %+v", in)
	}
	c := in.Docs[0].Calls[0]
	if c.Endpoint != "GetPost" || len(in.Tables[c.Query]) != 1 || in.Claims["user-id"] != valueInteger || len(in.Ops) != 0 {
		t.Fatalf("input: %+v", in)
	}
}
