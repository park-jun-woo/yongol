//ff:func feature=pgmf type=test control=iteration dimension=1
//ff:what claimTypeFits — 클레임 타입별 허용 열 타입 표, 배열 차원, 클레임 타입이 아닌 값
package pgmf

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestClaimTypeFits(t *testing.T) {
	cases := []struct {
		claim       string
		typ         schema.Type
		known, fits bool
	}{
		{"uuid", schema.Type{Kind: schema.KindUUID}, true, true},
		{"uuid", schema.Type{Kind: schema.KindString}, true, false},
		{"string", schema.Type{Kind: schema.KindString, Length: 20}, true, true},
		{"string", schema.Type{Kind: schema.KindString, ArrayDims: 1}, true, false},
		{"int64", schema.Type{Kind: schema.KindInteger, Bits: 64}, true, true},
		{"int64", schema.Type{Kind: schema.KindInteger, Bits: 32}, true, false},
		{"int32", schema.Type{Kind: schema.KindInteger, Bits: 32}, true, true},
		{"bool", schema.Type{Kind: schema.KindBoolean}, true, true},
		{"[]string", schema.Type{Kind: schema.KindString, ArrayDims: 1}, true, true},
		{"[]string", schema.Type{Kind: schema.KindString}, true, false},
		{"text", schema.Type{Kind: schema.KindString}, false, false},
	}
	for _, c := range cases {
		if known, fits := claimTypeFits(c.claim, c.typ); known != c.known || fits != c.fits {
			t.Errorf("%s %+v: %v %v", c.claim, c.typ, known, fits)
		}
	}
}
