//ff:func feature=postgres type=test control=sequence
//ff:what indexColumns — 열 이름 키만 순서대로 고르고 식 키는 건너뛴다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestIndexColumns(t *testing.T) {
	ix := schema.Index{Parts: []schema.IndexPart{
		{Column: "tenant_id", Source: "tenant_id"},
		{Source: "lower(email)"},
		{Column: "created_at", Source: "created_at DESC"},
	}}
	if got := indexColumns(ix); !slices.Equal(got, []string{"tenant_id", "created_at"}) {
		t.Errorf("indexColumns = %#v", got)
	}
	exprOnly := schema.Index{Parts: []schema.IndexPart{{Source: "lower(email)"}}}
	if got := indexColumns(exprOnly); got != nil {
		t.Errorf("expression-only index columns = %#v, want nil", got)
	}
}
