//ff:func feature=openapi type=test-helper control=sequence
//ff:what bodyDoc — 요청 본문 스키마 하나(들여쓰기 14칸 YAML)를 담은 3.1.0 문서
package openapi

// bodyDoc returns an openapi: 3.1.0 document with one POST operation whose
// JSON request body schema is the given YAML, indented by 14 spaces. Its
// first line is line 11.
func bodyDoc(schema string) string {
	return "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    post:\n      operationId: A\n      requestBody:\n        content:\n          application/json:\n            schema:\n" + schema + "      responses:\n        \"200\": {description: ok}\n"
}
