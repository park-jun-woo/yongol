//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what classifyType — 알려진/모르는 이름, 문자·비트 길이, numeric 정밀도·스케일, 그 밖 수정자 무시, 배열 차원
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestClassifyType(t *testing.T) {
	cases := []struct {
		name string
		mods []int
		dims int
		want schema.Type
	}{
		{"int8", nil, 0, schema.Type{Kind: schema.KindInteger, Bits: 64}},
		{"inet", nil, 0, schema.Type{Kind: schema.KindOther}},
		{"inet", []int{5}, 1, schema.Type{Kind: schema.KindOther, ArrayDims: 1}},
		{"varchar", []int{255}, 0, schema.Type{Kind: schema.KindString, Length: 255}},
		{"varbit", []int{8}, 2, schema.Type{Kind: schema.KindBit, Length: 8, ArrayDims: 2}},
		{"numeric", []int{10, 2}, 0, schema.Type{Kind: schema.KindDecimal, Precision: 10, Scale: 2}},
		{"numeric", []int{12}, 0, schema.Type{Kind: schema.KindDecimal, Precision: 12}},
		{"timestamptz", []int{3}, 0, schema.Type{Kind: schema.KindTimestamp, TimeZone: true}},
		{"text", nil, 1, schema.Type{Kind: schema.KindString, ArrayDims: 1}},
	}
	for _, c := range cases {
		if got := classifyType(c.name, c.mods, c.dims); got != c.want {
			t.Errorf("classifyType(%q, %v, %d) = %+v, want %+v", c.name, c.mods, c.dims, got, c.want)
		}
	}
	if typeClasses["varchar"].Length != 0 {
		t.Errorf("classifyType mutated typeClasses: %+v", typeClasses["varchar"])
	}
}
