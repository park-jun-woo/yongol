//ff:func feature=features type=test control=sequence
//ff:what requiredTables — 테이블 키 순서로 빈 name, has_many·belongs_to의 빈 항목, 상태의 빈 이름·빈 다음 상태를 찾는다
package features

import "testing"

func TestRequiredTables(t *testing.T) {
	doc := mustParse(t, `tables:
  users:
    name: 사용자
    has_many: [posts]
  posts:
    has_many: [post_images, ""]
    belongs_to: [""]
    states: {판매중: [""], "": []}
`)
	got := requiredTables(doc)
	expectFindings(t, got,
		"tables.posts.name",
		"tables.posts.has_many[1]",
		"tables.posts.belongs_to[0]",
		"tables.posts.states.판매중[0]",
		"tables.posts.states.",
	)
	if got[0].Message != "table posts name is required" {
		t.Errorf("message: %q", got[0].Message)
	}
}
