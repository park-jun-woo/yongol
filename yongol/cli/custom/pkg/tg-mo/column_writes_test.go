//ff:func feature=tgmo type=test control=sequence
//ff:what columnWrites — UPDATE SET 상태 열(매개변수·리터럴), WITH 안 UPDATE, ON CONFLICT DO UPDATE는 참; 다른 열·테이블, INSERT만, $N은 거짓
package tgmo

import "testing"

func TestColumnWrites(t *testing.T) {
	src := "-- name: A :exec\nUPDATE posts SET status = @next WHERE id = @id;\n" +
		"-- name: B :exec\nUPDATE posts SET status = 'hidden', updated_at = NOW() WHERE id = @id;\n" +
		"-- name: C :one\nWITH u AS (UPDATE posts SET status = 'ended' WHERE id = @id RETURNING id) INSERT INTO logs (post_id) SELECT id FROM u RETURNING id;\n" +
		"-- name: D :exec\nINSERT INTO posts (id, status) VALUES (@id, @status) ON CONFLICT (id) DO UPDATE SET status = EXCLUDED.status;\n" +
		"-- name: E :exec\nUPDATE posts SET title = @title WHERE status = 'draft' AND id = @id;\n" +
		"-- name: F :exec\nUPDATE users SET status = @status WHERE id = @id;\n" +
		"-- name: G :exec\nINSERT INTO posts (id, status) VALUES (@id, @status);\n" +
		"-- name: H :exec\nUPDATE posts SET status = $1 WHERE id = $2;\n"
	qs := parseQueries(t, "dbs/main/models/post/posts.sql", src)
	want := map[string]bool{"A": true, "B": true, "C": true, "D": true}
	for _, q := range qs {
		writes, guarded := columnWrites(&q, "posts", "status", nil)
		if got := writes > guarded; got != want[q.Name] {
			t.Errorf("%s: %v", q.Name, got)
		}
	}
}

func TestGuardedUpdate(t *testing.T) {
	keys := map[string]bool{transitionKey("posts", "open → ended"): true, transitionKey("posts", "draft → ended"): true}
	for where, want := range map[string]bool{
		"status = 'open'":                                   false,
		"id = @id AND status IN ('draft','open')":           false,
		"status IN ('draft','bad')":                         true,
		"status NOT IN ('draft','open')":                    true,
		"status = 'open' OR id = @id":                       true,
		"status = @old":                                     true,
		"other = 'open'":                                    true,
		"EXISTS (SELECT 1 FROM logs WHERE status = 'open')": true,
	} {
		q := parseQueries(t, "dbs/main/models/post/posts.sql", "-- name: Close :one\nWITH u AS (UPDATE posts SET status = 'ended' WHERE "+where+" RETURNING id) SELECT id FROM u;\n")
		writes, guarded := columnWrites(&q[0], "posts", "status", keys)
		if (writes > guarded) != want {
			t.Error(where)
		}
	}
}
