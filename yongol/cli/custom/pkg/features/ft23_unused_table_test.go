//ff:func feature=features type=test control=sequence
//ff:what FTL-003 — 어떤 op data에도 없는 테이블을 키 순서로 찾고, 쓰이는 테이블은 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestFt23UnusedTable(t *testing.T) {
	doc := mustParse(t, `tables:
  posts:
    name: 판매글
  logs:
    name: 기록
  audits:
    name: 감사
features:
  - id: post
    name: 판매글
    ops:
      - op: ListPosts
        path: GET /api/v1/posts
        data: {posts: R}
`)
	got := ft23UnusedTable(doc)
	expectFindings(t, got, "tables.audits", "tables.logs")
	if !strings.Contains(got[1].Message, `table "logs" is not in the data of any op`) {
		t.Errorf("message: %s", got[1].Message)
	}
}
