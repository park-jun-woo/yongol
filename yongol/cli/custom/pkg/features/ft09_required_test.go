//ff:func feature=features type=test control=sequence
//ff:what FTV-008 — feature·op·table의 빈 필수 값을 feature, op, table 순으로 모두 찾는다, 예시 문서는 발견 0
package features

import "testing"

func TestFt09Required(t *testing.T) {
	doc := mustParse(t, `tables:
  posts:
    has_many: [""]
features:
  - id: post
    name: 판매글
    ops:
      - op: CreatePost
        desc: 올린다
`)
	expectFindings(t, ft09Required(doc),
		"features[0].desc",
		"features[0].ops[0].path",
		"tables.posts.name",
		"tables.posts.has_many[0]",
	)
	expectFindings(t, ft09Required(mustParse(t, exampleFeatures())))
}
