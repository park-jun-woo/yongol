//ff:func feature=mopg type=test control=sequence
//ff:what refKey — 한정 없는 이름은 public, 한정한 이름은 그 schema
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestRefKey(t *testing.T) {
	if got := refKey(schema.TableRef{Name: "a", Alias: "x"}); got != "public.a" {
		t.Errorf("unqualified: %s", got)
	}
	if got := refKey(schema.TableRef{Schema: "s", Name: "a"}); got != "s.a" {
		t.Errorf("qualified: %s", got)
	}
}
