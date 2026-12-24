//ff:func feature=oapg type=util control=iteration dimension=2
//ff:what inlineEntity — 인라인 응답의 맨 위 키(둘 이상)가 모두 열인 테이블을 가리키는 스키마가 하나뿐이면 그 이름(없거나 여럿이면 빈 글자)
package oapg

import "github.com/park-jun-woo/yongol/pkg/openapi"

// inlineEntity attributes an inline response with top-level keys to an
// entity: the one components.schemas schema of doc naming a DDL table
// (tableSchemas) whose table has every key as a column. Fewer than two
// keys, no such schema or more than one give "".
func inlineEntity(in *input, doc *openapi.Document, keys []string) string {
	if len(keys) < 2 {
		return ""
	}
	found := ""
	for _, ts := range tableSchemas(in, false) {
		if ts.Doc != doc || !hasColumns(ts.Tables, keys) {
			continue
		}
		if found != "" {
			return ""
		}
		found = ts.Name
	}
	return found
}
