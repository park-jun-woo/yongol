//ff:func feature=schema type=accessor control=iteration dimension=1
//ff:what Table.Column — 이름으로 열을 찾아 포인터를 준다(없으면 nil)
package schema

// Column returns the column named name, or nil when the table has none.
// The pointer aliases t.Columns, so writes through it change the table.
func (t *Table) Column(name string) *Column {
	for i := range t.Columns {
		if t.Columns[i].Name == name {
			return &t.Columns[i]
		}
	}
	return nil
}
