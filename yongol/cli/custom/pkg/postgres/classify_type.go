//ff:func feature=postgres type=parser control=selection
//ff:what classifyType — 정규 타입 이름·수정자·배열 차원을 중립 Type으로 분류한다
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// classifyType classifies a canonical PostgreSQL type. Modifiers become
// Length for character and bit types and Precision/Scale for numeric;
// other modifiers (time precision, interval fields) stay in RawType only.
func classifyType(name string, mods []int, dims int) schema.Type {
	t, ok := typeClasses[name]
	if !ok {
		t = schema.Type{Kind: schema.KindOther}
	}
	t.ArrayDims = dims
	switch {
	case len(mods) == 0:
	case t.Kind == schema.KindString || t.Kind == schema.KindBit:
		t.Length = mods[0]
	case t.Kind == schema.KindDecimal:
		t.Precision = mods[0]
		t.Scale = modAt(mods, 1)
	}
	return t
}
