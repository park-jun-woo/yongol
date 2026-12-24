//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what ParseQueryDir — models/<featureId>/*.sql을 경로 순으로 읽어 쿼리에 feature를 붙이고, 배치 위반(MOP-010·011·012)·feature 폴더 사이 이름 중복·읽기 실패를 진단하며, 두 번 돌려도 같다
package postgres

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseQueryDir(t *testing.T) {
	dir := writeModelsTree(t, map[string]string{
		"post/posts.sql":    "-- name: PostGet :one\nSELECT * FROM posts WHERE id = $1;\n",
		"chat/posts.sql":    "-- name: PostList :many\nSELECT id FROM posts LIMIT 10;\n-- name: PostGet :one\nSELECT 1;\n",
		"chat/.hidden.sql":  "-- name: Hidden :one\nSELECT 1;\n",
		"chat/notes.md":     "# notes\n",
		"chat/x.sql":        "->chat/gone.sql",
		"root.sql":          "-- name: Root :one\nSELECT 1;\n",
		"notes.txt":         "-- name: Notes :one\nSELECT 1;\n",
		"post/sub/deep.sql": "-- name: Deep :one\nSELECT 1;\n",
	})

	queries, diags := ParseQueryDir(dir)
	// Path order: chat/ before post/, so chat's PostGet wins; the model
	// file posts.sql in two feature folders is read twice, each query with
	// its own feature.
	if len(queries) != 2 || queries[0].Name != "PostList" || queries[0].Feature != "chat" ||
		queries[1].Name != "PostGet" || queries[1].Feature != "chat" || queries[1].Pos.File != filepath.Join(dir, "chat", "posts.sql") {
		t.Fatalf("queries = %+v", queries)
	}
	want := []struct {
		file, code string
	}{
		{"chat/x.sql", schema.CodeQueryRead},
		{"notes.txt", schema.CodeQueryStrayFile},
		{"post/posts.sql", schema.CodeQueryDuplicate},
		{"post/sub", schema.CodeQueryNestedDir},
		{"root.sql", schema.CodeQueryRootFile},
	}
	if len(diags) != len(want) {
		t.Fatalf("diags = %v", diags)
	}
	for i, w := range want {
		if diags[i].File != filepath.Join(dir, w.file) || diags[i].Code != w.code {
			t.Errorf("diag %d = %v, want %s %s", i, diags[i], w.file, w.code)
		}
	}
	if diags[2].Pos != (diagnostic.Pos{File: filepath.Join(dir, "post", "posts.sql"), Line: 1, Col: 1}) {
		t.Errorf("duplicate at %v", diags[2].Pos)
	}

	// Deterministic: a second run gives the same result.
	q2, d2 := ParseQueryDir(dir)
	a, _ := json.Marshal([]any{queries, diags})
	b, _ := json.Marshal([]any{q2, d2})
	if string(a) != string(b) {
		t.Errorf("second run differs")
	}

	// A missing directory is reported.
	_, diags = ParseQueryDir(filepath.Join(dir, "none"))
	if len(diags) != 1 || diags[0].Code != schema.CodeQueryRead {
		t.Errorf("missing dir: %v", diags)
	}
}
