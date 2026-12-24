//ff:type feature=asyncapi type=model
//ff:what keywordKind — 스키마 키워드의 값이 데이터인지, 스키마(또는 스키마 목록)인지, 이름 → 스키마 맵인지
package asyncapi

type keywordKind int

const (
	dataKeyword   keywordKind = iota // literal value, may hold anything
	schemaKeyword                    // a schema or a list of schemas
	mapKeyword                       // name → schema (dependencies: or a list of names)
)
