//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what queryHasMarker — 줄 주석·블록 주석 안의 낱말로서만 면제 표시를 찾는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestQueryHasMarker(t *testing.T) {
	cases := map[string]bool{
		"-- +no-pagination":           true,
		"--+no-pagination":            true,
		"/* +no-pagination */":        true,
		"-- small set +no-pagination": true,
		"-- +no-paginations":          false,
		"-- no-pagination":            false,
		"-- list all users":           false,
	}
	for text, want := range cases {
		q := schema.Query{Comments: []schema.Comment{{Text: text}}}
		if got := queryHasMarker(q, noPagination); got != want {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
	if queryHasMarker(schema.Query{}, noPagination) {
		t.Error("no comments: want false")
	}
}
