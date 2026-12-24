//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what rowKind — 쓰는 것이 모두 모델 결과이고 꼴이 같을 때만 그 꼴(nil 쓰기·꼴이 갈림·쓰기 없음은 모름)
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestRowKind(t *testing.T) {
	many := &schema.Query{Name: "A", Cmd: schema.CmdMany}
	many2 := &schema.Query{Name: "B", Cmd: schema.CmdMany}
	rows := &schema.Query{Name: "C", Cmd: schema.CmdExecRows}
	for _, tc := range []struct {
		name    string
		writers []*schema.Query
		sub     string
		want    valueKind
	}{
		{"none", nil, "", valueUnknown},
		{"one list", []*schema.Query{many}, "", valueArray},
		{"same kind", []*schema.Query{many, many2}, "", valueArray},
		{"kinds differ", []*schema.Query{many, rows}, "", valueUnknown},
		{"other writer", []*schema.Query{many, nil}, "", valueUnknown},
		{"other writer first", []*schema.Query{nil, many}, "", valueUnknown},
		{"sub of a list", []*schema.Query{many}, "id", valueUnknown},
		{"execrows", []*schema.Query{rows}, "", valueInteger},
	} {
		if got := rowKind(tc.writers, tc.sub, nil); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
