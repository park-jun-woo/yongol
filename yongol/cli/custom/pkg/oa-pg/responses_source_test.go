//ff:func feature=oapg type=test-helper control=iteration dimension=1
//ff:what responsesSource — 시험용 원문: items·tags 테이블, Item·Tag 스키마, 응답 스키마마다 GET operation 하나(Op1, Op2, …; 200 응답)
package oapg

import "strconv"

// responsesSource is a test source with tables items (id, name, note)
// and tags (id, label), their schemas Item and Tag, and one GET
// operation OpN at /pN per response schema (flow YAML) answering 200
// with it.
func responsesSource(schemas ...string) string {
	src := "=== dbs/main/items.sql\nCREATE TABLE items (\n    id BIGINT PRIMARY KEY,\n    name TEXT NOT NULL,\n    note TEXT NOT NULL\n);\nCREATE TABLE tags (\n    id BIGINT PRIMARY KEY,\n    label TEXT NOT NULL\n);\n" +
		"=== api/openapi.yaml\nopenapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n"
	for i, s := range schemas {
		n := strconv.Itoa(i + 1)
		src += "  /p" + n + ":\n    get:\n      operationId: Op" + n + "\n      responses:\n        \"200\":\n          description: ok\n          content:\n            application/json:\n              schema: " + s + "\n"
	}
	return src + "components:\n  schemas:\n    Item:\n      type: object\n      properties: {id: {type: integer, format: int64}, name: {type: string}, note: {type: string}}\n    Tag:\n      type: object\n      properties: {id: {type: integer, format: int64}, label: {type: string}}\n"
}
