//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what findTarget — 줄 끝 주석은 그 줄의 요소(끝 , ; 건너뜀), 자기 줄 주석은 바로 아래에서 시작하는 요소, 그런 요소가 없으면 못 찾음
package postgres

import "testing"

func TestFindTarget(t *testing.T) {
	cases := []struct {
		name, sql string
		want      string
		found     bool
	}{
		{"trailing column before comma", "CREATE TABLE t (\n  a int, -- @x\n  b int\n);", "column a", true},
		{"trailing last column", "CREATE TABLE t (\n  a int,\n  b int -- @x\n);", "column b", true},
		{"trailing column with constraint", "CREATE TABLE t (\n  a int NOT NULL DEFAULT 0, -- @x\n  b int\n);", "column a", true},
		{"trailing open paren is the table", "CREATE TABLE t ( -- @x\n  a int\n);", "table t", true},
		{"trailing closing semicolon is the table", "CREATE TABLE t (\n  a int\n); -- @x", "table t", true},
		{"trailing table constraint", "CREATE TABLE t (\n  a int,\n  PRIMARY KEY (a) -- @x\n);", "table constraint", true},
		{"trailing block comment", "CREATE TABLE t (\n  a int /* @x */,\n  b int\n);", "column a", true},
		{"own line above table", "-- @x\nCREATE TABLE t (a int);", "table t", true},
		{"own line above column", "CREATE TABLE t (\n  a int,\n  -- @x\n  b int\n);", "column b", true},
		{"several comment lines above column", "CREATE TABLE t (\n  -- @x\n  -- prose\n  a int\n);", "column a", true},
		{"own line above insert", "CREATE TABLE t (a int);\n-- @x\nINSERT INTO t VALUES (1);", "INSERT statement", true},
		{"own line above added column", "ALTER TABLE t\n  -- @x\n  ADD COLUMN c int;", "", false},
		{"own line above ADD COLUMN name", "ALTER TABLE t ADD COLUMN\n  -- @x\n  c int;", "column c", true},
		{"own line above continuation", "CREATE TABLE t (\n  a int\n  -- @x\n  NOT NULL\n);", "", false},
		{"own line above closing paren", "CREATE TABLE t (\n  a int\n  -- @x\n);", "", false},
		{"own line at end of file", "CREATE TABLE t (a int);\n-- @x", "", false},
		{"trailing after one-line table", "CREATE TABLE t (a int, b int); -- @x", "table t", true},
		{"trailing after multi-line string", "CREATE TABLE t (\n  a text DEFAULT 'x\ny' -- @x\n);", "column a", true},
		{"blank line between", "-- @x\n\nCREATE TABLE t (a int);", "table t", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f, frags := convertTestFile(t, c.sql)
			el, found := findTarget(f, allElems(frags), firstComment(t, f))
			if el.what != c.want || found != c.found {
				t.Errorf("got (%q, %v) want (%q, %v)", el.what, found, c.want, c.found)
			}
		})
	}
}
