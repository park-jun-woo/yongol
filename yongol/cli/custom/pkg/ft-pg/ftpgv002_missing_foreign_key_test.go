//ff:func feature=ftpg type=test control=sequence
//ff:what FTPGV-002 — 부모로 가는 FK가 없는 belongs_to 항목만, 그 항목 위치로. <부모>_id 이름만 맞는 열은 FK가 아니고, DDL에 없는 테이블은 건너뛴다
package ftpg

import "testing"

func TestFtpgv002MissingForeignKey(t *testing.T) {
	feat := "=== features.yaml\ntables:\n  users:\n    name: 회원\n  shops:\n    name: 가게\n  posts:\n    name: 판매글\n    belongs_to: [shops, users, ghosts]\n"
	ddl := "=== dbs/main/schema.sql\nCREATE TABLE users (id BIGINT PRIMARY KEY);\nCREATE TABLE shops (id BIGINT PRIMARY KEY);\n"
	bad := feat + ddl + "CREATE TABLE posts (id BIGINT PRIMARY KEY, user_id BIGINT NOT NULL, shop_id BIGINT NOT NULL REFERENCES shops(id));\n"
	got := checkSource(t, bad)
	var fk []int
	for _, d := range got {
		if d.Code == CodeFTPGV002 {
			fk = append(fk, d.Pos.Line)
			if d.Message != `features table "posts" belongs to "users", but DDL table posts has no foreign key referencing users` {
				t.Errorf("message: %s", d.Message)
			}
		}
	}
	if len(fk) != 1 || fk[0] != 8 {
		t.Fatalf("fire: %+v", got)
	}
	good := feat + ddl + "CREATE TABLE posts (id BIGINT PRIMARY KEY, user_id BIGINT NOT NULL, shop_id BIGINT NOT NULL, FOREIGN KEY (user_id) REFERENCES users(id), FOREIGN KEY (shop_id) REFERENCES shops(id));\n"
	for _, d := range checkSource(t, good) {
		if d.Code == CodeFTPGV002 {
			t.Fatalf("no fire: %+v", d)
		}
	}
}
