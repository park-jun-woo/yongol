//ff:func feature=schema type=test control=sequence
//ff:what Table.Column — 이름으로 열을 찾아 Columns를 가리키는 포인터를 주고, 없으면 nil을 준다
package schema

import "testing"

func TestTableColumn(t *testing.T) {
	tb := &Table{Name: "users", Columns: []Column{{Name: "id"}, {Name: "email"}, {Name: "id", RawType: "dup"}}}

	c := tb.Column("email")
	if c == nil || c != &tb.Columns[1] {
		t.Fatalf("Column(email) = %p, want %p", c, &tb.Columns[1])
	}
	c.Nullable = true
	if !tb.Columns[1].Nullable {
		t.Error("write through the pointer did not change the table")
	}
	// The first match wins.
	if c := tb.Column("id"); c != &tb.Columns[0] {
		t.Errorf("Column(id) = %+v, want the first id", c)
	}
	// Names compare exactly.
	if c := tb.Column("Email"); c != nil {
		t.Errorf("Column(Email) = %+v, want nil", c)
	}
	if c := (&Table{}).Column("id"); c != nil {
		t.Errorf("empty table: %+v", c)
	}
}
