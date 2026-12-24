//ff:func feature=postgres type=test control=sequence
//ff:what ParseFile 회귀 — 여러 줄에 걸친 열 정의를 한 열로 읽고 줄 끝 주석 표시도 붙인다(레거시는 한 줄 가정)
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseFile_MultilineColumn(t *testing.T) {
	sql := "CREATE TABLE orders (\n" +
		"  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,\n" +
		"  status\n" +
		"    VARCHAR(20)\n" +
		"    NOT NULL -- @sensitive\n" +
		"    DEFAULT 'draft'\n" +
		"    CHECK (status IN ('draft',\n" +
		"                      'paid')),\n" +
		"  buyer_id BIGINT -- @nullable\n" +
		"    REFERENCES users (id)\n" +
		"    ON DELETE CASCADE\n" +
		");\n" +
		"CREATE TABLE users (id BIGINT PRIMARY KEY);\n"
	tables, diags := ParseFile("orders.sql", []byte(sql))
	if len(diags) != 0 {
		t.Fatalf("diags=%v", diags)
	}
	o := tables[0]
	if o.Name != "orders" || len(o.Columns) != 3 {
		t.Fatalf("table %s with %d columns", o.Name, len(o.Columns))
	}
	st := o.Column("status")
	if st.RawType != "varchar(20)" || st.Type.Length != 20 || !st.NotNull || st.Default != "'draft'" || !st.Sensitive {
		t.Errorf("status = %+v", *st)
	}
	if st.Pos != (diagnostic.Pos{File: "orders.sql", Line: 3, Col: 3}) {
		t.Errorf("status pos = %+v", st.Pos)
	}
	if !slices.Equal(o.Checks[0].Values, []string{"draft", "paid"}) || o.Checks[0].Column != "status" {
		t.Errorf("check = %+v", o.Checks[0])
	}
	fk := o.ForeignKeys[0]
	if !slices.Equal(fk.Columns, []string{"buyer_id"}) || fk.RefTable != "users" || fk.OnDelete != schema.FKCascade {
		t.Errorf("fk = %+v", fk)
	}
}
