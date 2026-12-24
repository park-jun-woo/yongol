//ff:func feature=mopg type=test control=sequence
//ff:what newInput — 두 맵에 다 있는 DB만, 이름 순으로
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestNewInput(t *testing.T) {
	ts := []schema.Table{{Name: "a"}}
	qs := []schema.Query{{Name: "Q"}}
	in := newInput(map[string][]schema.Table{"b": ts, "a": nil, "c": ts}, map[string][]schema.Query{"a": qs, "b": nil, "d": qs})
	if len(in.DBs) != 2 || in.DBs[0].Name != "a" || in.DBs[0].Tables != nil || len(in.DBs[0].Queries) != 1 || in.DBs[1].Name != "b" || len(in.DBs[1].Tables) != 1 {
		t.Fatalf("dbs: %+v", in.DBs)
	}
}
