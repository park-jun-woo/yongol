//ff:func feature=postgres type=test control=sequence
//ff:what zeroRefColumn — REFERENCES가 적은 열, 없으면 한 열 기본키, 정할 수 없으면 ""
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestZeroRefColumn(t *testing.T) {
	one := &schema.Table{PrimaryKey: []string{"id"}}
	two := &schema.Table{PrimaryKey: []string{"org_id", "id"}}
	if got := zeroRefColumn(schema.ForeignKey{RefColumns: []string{"code"}}, one); got != "code" {
		t.Errorf("named: %q", got)
	}
	if got := zeroRefColumn(schema.ForeignKey{}, one); got != "id" {
		t.Errorf("primary key: %q", got)
	}
	if got := zeroRefColumn(schema.ForeignKey{}, two); got != "" {
		t.Errorf("two-column primary key: %q", got)
	}
}
