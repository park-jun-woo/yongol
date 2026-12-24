//ff:func feature=oatg type=test control=sequence
//ff:what Check — nil 집합은 진단 없음, 진단은 검증 단계·코드 수준으로 위치 순, nil·모델 없는 OpenAPI 문서는 건너뛴다
package oatg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheck(t *testing.T) {
	if Check(nil, map[string]*openapi.Document{"shop": parseAPI(t, testAPI)}, nil) != nil {
		t.Fatal("nil set")
	}
	doc := parseDoc(t, "services/post/CreatePost.md", testDoc("CreatePost",
		"{code: 500, message: \"x\"} 로 `error`.`Response` 한다",
		"{title: 맥락[\"request\"][\"titel\"]} 로 `response`.`JSON` 한다"))
	set := &tangdown.Set{Docs: []*tangdown.Document{doc}}
	got := Check(set, map[string]*openapi.Document{"shop": parseAPI(t, testAPI), "nil": nil, "empty": {}}, nil)
	if len(got) != 5 || got[0].Code != CodeOATGL001 || got[1].Code != CodeOATGL001 || got[2].Code != CodeOATGV004 || got[3].Code != CodeOATGV001 || got[4].Code != CodeOATGV005 {
		t.Fatalf("%v", got)
	}
	if got[2].Phase != diagnostic.PhaseValidate || got[2].Level != diagnostic.LevelCheck || got[2].Pos.File != "services/post/CreatePost.md" {
		t.Fatalf("%+v", got[2])
	}
	if got[0].Level != diagnostic.LevelLint {
		t.Fatalf("%+v", got[0])
	}
}
