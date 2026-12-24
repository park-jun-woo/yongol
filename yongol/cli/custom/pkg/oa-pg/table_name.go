//ff:func feature=oapg type=util control=sequence
//ff:what tableName — 스키마 이름이 가리키는 테이블 이름(snake_case 복수, Building → buildings)
package oapg

import "github.com/jinzhu/inflection"

// tableName is the DDL table a components.schemas name stands for: the
// name in snake_case, plural (legacy XDO-77: Building → buildings,
// BuildingTransaction → building_transactions).
func tableName(schemaName string) string {
	return inflection.Plural(snake(schemaName))
}
