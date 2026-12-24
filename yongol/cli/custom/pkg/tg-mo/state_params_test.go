//ff:func feature=tgmo type=test control=sequence
//ff:what stateParams — UPDATE SET 상태 열 = @x의 x만(다른 테이블·열·WHERE·INSERT·$N은 아님)
package tgmo

import (
	"slices"
	"testing"
)

func TestStateParams(t *testing.T) {
	src := "-- name: A :exec\nUPDATE posts SET status = @next, title = @title WHERE status = @cur AND id = @id;\n" +
		"-- name: B :exec\nINSERT INTO posts (id, status) VALUES (@id, @status);\n" +
		"-- name: C :exec\nUPDATE posts SET status = $1 WHERE id = @id;\n" +
		"-- name: D :exec\nUPDATE users SET status = @status WHERE id = @id;\n"
	qs := parseQueries(t, "dbs/main/models/post/posts.sql", src)
	if got := stateParams(&qs[0], "posts", "status"); !slices.Equal(got, []string{"next"}) {
		t.Errorf("update: %v", got)
	}
	for _, q := range qs[1:] {
		if got := stateParams(&q, "posts", "status"); got != nil {
			t.Errorf("%s: %v", q.Name, got)
		}
	}
}
