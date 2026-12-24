//ff:func feature=tgmo type=test control=sequence
//ff:what Check — nil이면 없음, 규칙을 모두 돌려 위치 순·validate·check 수준으로, 쿼리는 모든 DB에서 찾는다
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheck(t *testing.T) {
	if d := Check(nil, map[string][]schema.Query{}, nil, nil, nil); d != nil {
		t.Fatalf("nil set: %v", d)
	}
	if d := Check(&tangdown.Set{}, nil, nil, nil, nil); d != nil {
		t.Fatalf("nil queries: %v", d)
	}
	qs := parseQueries(t, "dbs/log/models/log/logs.sql", "-- name: LogAdd :exec\nINSERT INTO logs (a, b) VALUES (@a, @b);\n")
	doc := parseDoc(t, "services/post/GetPost.md", flowSource("{a: 맥락[\"request\"][\"a\"]} 로 `모델`.`LogAdd` 해서 {result: 맥락[\"logs\"]} 에 쓴다", "{a: 맥락[\"request\"][\"a\"]} 로 `모델`.`Nope` 한다"))
	d := Check(&tangdown.Set{Docs: []*tangdown.Document{doc}}, map[string][]schema.Query{"log": qs}, nil, nil, nil)
	if len(d) != 3 || d[0].Code != CodeTGMOV003 || d[1].Code != CodeTGMOV005 || d[2].Code != CodeTGMOV001 || d[0].Phase != diagnostic.PhaseValidate || d[0].Level != diagnostic.LevelCheck {
		t.Fatalf("diags: %v", d)
	}
}
