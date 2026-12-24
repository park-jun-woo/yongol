//ff:func feature=postgres type=test control=sequence
//ff:what ParseFile — DEFAULT ARRAY[1, 2]의 대괄호 안 ","에서 기본값 원문이 끊기지 않는다(회귀)
package postgres

import "testing"

func TestParseFileArrayDefault(t *testing.T) {
	tables, diags := ParseFile("t.sql", []byte("CREATE TABLE t (a int[] NOT NULL DEFAULT ARRAY[1, 2], b int NOT NULL);\n"))
	if len(diags) != 0 || len(tables) != 1 || len(tables[0].Columns) != 2 || tables[0].Columns[0].Default != "ARRAY[1, 2]" {
		t.Fatalf("tables=%+v diags=%v", tables, diags)
	}
}
