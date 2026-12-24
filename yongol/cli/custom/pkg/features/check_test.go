//ff:func feature=features type=test control=iteration dimension=1
//ff:what Check — 사양 예시는 진단 0, 틀린 문서(상태 전이 포함, 빈 문서)는 규칙 표의 코드·수준·위치로 위치 순 정렬된 진단(validate 단계)
package features

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheck(t *testing.T) {
	expectDiags(t, Check(mustParse(t, exampleFeatures())))
	expectDiags(t, Check(mustParse(t, reformattedFeatures())))

	doc := mustParse(t, `tables:
  posts:
    name: posts
features:
  - id: Post
    name: 판매글
    desc: d
    ops:
      - op: create_post
        path: post /posts
        desc: d
        data: {posts: RC, tags: C}
  - id: post2
    name: 판매글
    desc: d
`)
	diags := Check(doc)
	expectDiags(t, diags, "FTL-004 3:5", "FTV-006 5:5", "FTV-003 9:9", "FTV-004 10:9", "FTV-014 12:16", "FTV-012 12:27", "FTV-007 13:5", "FTL-001 14:5")
	levels := map[string]diagnostic.Level{"FTL-004": diagnostic.LevelLint, "FTV-006": diagnostic.LevelCheck, "FTV-003": diagnostic.LevelCheck}
	for _, d := range diags[:3] {
		if d.Level != levels[d.Code] || d.Phase != diagnostic.PhaseValidate || d.File != "features.yaml" || d.Advice == "" {
			t.Errorf("diagnostic %+v", d)
		}
	}
	expectDiags(t, Check(mustParse(t, "")), "FTV-013 1:1")

	// state rules: undefined next and self-transition stop generation, unreachable and single state do not
	diags = Check(mustParse(t, `tables:
  posts:
    name: 판매글
    states: {판매중: [판매중, 삭제됨], 숨김: []}
  users:
    name: 사용자
    states: {active: []}
features:
  - id: post
    name: 판매글
    desc: d
    ops:
      - {op: ListPosts, path: GET /posts, desc: d, data: {posts: R, users: R}}
`))
	expectDiags(t, diags, "FTV-019 4:26", "FTV-018 4:37", "FTL-006 4:49", "FTL-007 7:5")
	if diags[0].Level != diagnostic.LevelCheck || diags[1].Level != diagnostic.LevelCheck || diags[2].Level != diagnostic.LevelLint || diags[3].Level != diagnostic.LevelLint {
		t.Errorf("levels: %+v", diags)
	}
}
