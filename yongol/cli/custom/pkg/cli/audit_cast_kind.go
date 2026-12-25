//ff:func feature=cli type=util control=selection
//ff:what auditCastKind — 서로 바꿔도 값이 그대로인 형 이름의 묶음(문자열, 정수), 그 밖은 빈 값
package cli

import "github.com/park-jun-woo/yongol/pkg/schema"

// auditCastKind returns the kind of the types that hold the same value
// when one is stored as another: character strings and integers. "" for
// any other type name.
func auditCastKind(name string) schema.TypeKind {
	switch name {
	case "text", "varchar", "citext":
		return schema.KindString
	case "int2", "int4", "int8":
		return schema.KindInteger
	default:
		return ""
	}
}
