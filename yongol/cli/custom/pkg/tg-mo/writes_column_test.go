//ff:func feature=tgmo type=test control=sequence
//ff:what writesColumn — UPDATE·ON CONFLICT DO UPDATE의 대상 열만 참(테이블 대소문자 무시), ON CONFLICT 없는 INSERT·SELECT는 거짓
package tgmo

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestWritesColumn(t *testing.T) {
	cases := map[string]bool{
		"UPDATE Posts SET status = 'a'": true,
		"UPDATE posts SET title = 'a'":  false,
		"INSERT INTO posts (id, status) VALUES (1, 'a') ON CONFLICT (id) DO UPDATE SET status = 'b'": true,
		"INSERT INTO posts (id, status) VALUES (1, 'a')":                                             false,
		"SELECT status FROM posts":                                                                   false,
	}
	for sql, want := range cases {
		tree, err := pg.Parse(sql)
		if err != nil {
			t.Fatal(err)
		}
		st := tree.GetStmts()[0].GetStmt()
		var got bool
		if u := st.GetUpdateStmt(); u != nil {
			got = writesColumn(u, "posts", "status")
		} else if i := st.GetInsertStmt(); i != nil {
			got = writesColumn(i, "posts", "status")
		} else {
			got = writesColumn(st.GetSelectStmt(), "posts", "status")
		}
		if got != want {
			t.Errorf("%s: %v", sql, got)
		}
	}
}
