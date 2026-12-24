//ff:func feature=oapg type=test-helper control=sequence
//ff:what itemSource — 시험용 원문: items 테이블(열 줄들)과 Item·ItemRow 스키마(속성 줄들), Item을 요청 본문으로 받는 POST /items를 둔 OpenAPI
package oapg

import "strings"

// itemSource is a test source with table items of the column lines cols
// and an OpenAPI document whose schemas Item (names items) and ItemRow
// (names no table) both have the property lines props, and operation
// CreateItem (POST /items) takes Item as its JSON request body.
func itemSource(cols, props []string) string {
	p := "\n      properties:\n        " + strings.Join(props, "\n        ") + "\n"
	return "=== dbs/main/items.sql\nCREATE TABLE items (\n    " + strings.Join(cols, ",\n    ") + "\n);\n" +
		"=== api/openapi.yaml\nopenapi: 3.1.0\ninfo: {title: t, version: \"1\"}\ncomponents:\n  schemas:\n    Item:\n      type: object" + p +
		"    ItemRow:\n      type: object" + p +
		"paths:\n  /items:\n    post:\n      operationId: CreateItem\n      requestBody:\n        content:\n          application/json:\n            schema: {$ref: '#/components/schemas/Item'}\n      responses:\n        \"204\": {description: ok}\n"
}
