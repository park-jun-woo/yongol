//ff:func feature=mopg type=test control=iteration dimension=1
//ff:what allowsSensitive — -- 와 /* */ 주석의 +allow-sensitive 낱말만, 다른 표시·글자 일부는 아님
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestAllowsSensitive(t *testing.T) {
	for _, text := range []string{"-- +allow-sensitive", "/* +no-pagination +allow-sensitive */", "--+allow-sensitive"} {
		if !allowsSensitive(schema.Query{Comments: []schema.Comment{{Text: "-- note"}, {Text: text}}}) {
			t.Errorf("marker: %q", text)
		}
	}
	for _, text := range []string{"-- +no-pagination", "-- allow-sensitive", "-- +allow-sensitive-x"} {
		if allowsSensitive(schema.Query{Comments: []schema.Comment{{Text: text}}}) {
			t.Errorf("not marker: %q", text)
		}
	}
}
