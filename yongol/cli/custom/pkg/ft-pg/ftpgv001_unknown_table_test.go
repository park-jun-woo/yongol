//ff:func feature=ftpg type=test control=sequence
//ff:what FTPGV-001 — DDL에 없는 features 테이블 키만, tables 키 위치로. 다른 DB·스키마에 있으면 아님
package ftpg

import "testing"

func TestFtpgv001UnknownTable(t *testing.T) {
	src := "=== features.yaml\ntables:\n  posts:\n    name: 판매글\n  users:\n    name: 회원\n" +
		"=== dbs/main/users.sql\nCREATE TABLE users (id BIGINT PRIMARY KEY);\n" +
		"=== dbs/logs/posts.sql\nCREATE TABLE audit.articles (id BIGINT PRIMARY KEY);\n"
	got := checkSource(t, src)
	if len(got) != 1 || got[0].Code != CodeFTPGV001 || got[0].Pos.Line != 2 || got[0].Message != `features table "posts" has no DDL table of that name in any database (specs/dbs/<DB>/*.sql)` {
		t.Fatalf("fire: %+v", got)
	}
	src += "=== dbs/logs/more.sql\nCREATE TABLE audit.posts (id BIGINT PRIMARY KEY);\n"
	if got := checkSource(t, src); len(got) != 0 {
		t.Fatalf("other database and schema count: %+v", got)
	}
}
