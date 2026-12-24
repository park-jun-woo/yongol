//ff:func feature=ftpg type=test control=sequence
//ff:what FTPGV-003 — 값으로 찾은 상태 열의 DEFAULT가 첫 상태가 아니거나 없을 때만, 첫 상태 위치로. 열을 못 정하면 판정하지 않는다
package ftpg

import "testing"

func TestFtpgv003InitialDefault(t *testing.T) {
	feat := "=== features.yaml\ntables:\n  posts:\n    name: 판매글\n    states:\n      draft: [published]\n      published: []\n=== dbs/main/posts.sql\n"
	cases := []struct {
		ddl  string
		want string // message, "" for none
	}{
		{"CREATE TABLE posts (id BIGINT PRIMARY KEY, status TEXT NOT NULL DEFAULT 'published' CHECK (status IN ('draft', 'published')));", `initial state "draft" of features table "posts" (its first state) is not the DEFAULT of its state column posts.status (DEFAULT 'published')`},
		{"CREATE TABLE posts (id BIGINT PRIMARY KEY, phase TEXT NOT NULL CHECK (phase IN ('draft', 'published', 'gone')));", `initial state "draft" of features table "posts" (its first state) is not the DEFAULT of its state column posts.phase (no DEFAULT)`},
		{"CREATE TABLE posts (id BIGINT PRIMARY KEY, stage TEXT NOT NULL DEFAULT 'published'::text);", `initial state "draft" of features table "posts" (its first state) is not the DEFAULT of its state column posts.stage (DEFAULT 'published'::text)`},
		{"CREATE TABLE posts (id BIGINT PRIMARY KEY, stage VARCHAR(20) NOT NULL DEFAULT 'draft'::character varying);", ""},
		{"CREATE TABLE posts (id BIGINT PRIMARY KEY, status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')));", ""},
		// CHECK 우선. DEFAULT 후보가 유일해도 CHECK가 둘이면 선택하지 않는다.
		{"CREATE TABLE posts (a TEXT NOT NULL DEFAULT 'published', b TEXT NOT NULL DEFAULT 'draft' CHECK (b IN ('draft','published')));", ""},
		{"CREATE TABLE posts (a TEXT NOT NULL DEFAULT 'published' CHECK (a IN ('draft','published')), b TEXT NOT NULL CHECK (b IN ('draft','published')));", ""},
		{"CREATE TABLE posts (a TEXT NOT NULL DEFAULT 'published' CHECK (a IN ('draft','published')));", `initial state "draft" of features table "posts" (its first state) is not the DEFAULT of its state column posts.a (DEFAULT 'published')`},
		// two columns qualify: not judged
		{"CREATE TABLE posts (id BIGINT PRIMARY KEY, a TEXT NOT NULL DEFAULT 'published', b TEXT NOT NULL DEFAULT 'draft');", ""},
		// the CHECK does not hold every state: no state column by CHECK, none by DEFAULT
		{"CREATE TABLE posts (id BIGINT PRIMARY KEY, status TEXT NOT NULL CHECK (status IN ('draft')));", ""},
	}
	for _, c := range cases {
		got := checkSource(t, feat+c.ddl+"\n")
		if c.want == "" {
			if len(got) != 0 {
				t.Errorf("%s: no fire: %+v", c.ddl, got)
			}
			continue
		}
		if len(got) != 1 || got[0].Code != CodeFTPGV003 || got[0].Pos.Line != 5 || got[0].Message != c.want {
			t.Errorf("%s: fire: %+v", c.ddl, got)
		}
	}
}
