//ff:func feature=postgres type=util control=sequence
//ff:what tableKey — 테이블 식별 키 "schema.name"
package postgres

// tableKey identifies a table within one database.
func tableKey(schemaName, name string) string {
	return schemaName + "." + name
}
