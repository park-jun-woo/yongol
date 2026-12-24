//ff:func feature=tgpg type=test control=sequence
//ff:what columnNames — 같은 이름 테이블 중 하나라도 kebab 열이 있으면 참
package tgpg

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestColumnNames(t *testing.T) {
	defs := []schema.Table{{Columns: []schema.Column{{Name: "id"}}}, {Columns: []schema.Column{{Name: "has_password"}}}}
	if !slices.Contains(columnNames(defs), "has-password") || slices.Contains(columnNames(defs), "has_password") || slices.Contains(columnNames(defs), "mail") {
		t.Fatal("columnNames")
	}
}
