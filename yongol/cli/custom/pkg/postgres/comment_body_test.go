//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what commentBody — -- 주석과 /* */ 주석에서 표시를 떼어낸 본문과 본문 시작 오프셋을 돌려준다
package postgres

import "testing"

func TestCommentBody(t *testing.T) {
	cases := []struct {
		name, sql string
		tok       int
		body      string
		off       int
	}{
		{"line comment", "-- @nullable", 0, " @nullable", 2},
		{"line comment after code", "SELECT 1; --@x k=v", 3, "@x k=v", 12},
		{"block comment", "/* @sensitive */", 0, " @sensitive ", 2},
		{"block comment after code", "SELECT /*@a*/ 1", 1, "@a", 9},
		{"multi-line block", "/* a\n b */", 0, " a\n b ", 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := testFile(t, c.sql)
			body, off := commentBody(f, f.tokens[c.tok])
			if body != c.body || off != c.off {
				t.Errorf("got (%q, %d) want (%q, %d)", body, off, c.body, c.off)
			}
		})
	}
}
