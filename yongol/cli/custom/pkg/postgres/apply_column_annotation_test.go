//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what applyColumnAnnotation — 열 표시마다 해당 열 필드 하나만 바꾸고(인자 값은 그대로), 열에 해당 없는 태그는 아무것도 바꾸지 않는다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestApplyColumnAnnotation(t *testing.T) {
	base := schema.Column{Name: "c", RawType: "text"}
	cases := []struct {
		tag  string
		args map[string]string
		want schema.Column
	}{
		{"nullable", nil, schema.Column{Name: "c", RawType: "text", Nullable: true}},
		{"sensitive", nil, schema.Column{Name: "c", RawType: "text", Sensitive: true}},
		{"nosensitive", nil, schema.Column{Name: "c", RawType: "text", NoSensitive: true}},
		{"archived", nil, schema.Column{Name: "c", RawType: "text", Archived: true}},
		{"rename", map[string]string{"from": "old", "to": "c"}, schema.Column{Name: "c", RawType: "text", RenameFrom: "old"}},
		{"cast", map[string]string{"using": "c::int"}, schema.Column{Name: "c", RawType: "text", CastUsing: "c::int"}},
		{"backfill", map[string]string{"default": "'n/a'"}, schema.Column{Name: "c", RawType: "text", Backfill: "'n/a'"}},
		{"func-managed", nil, base},
	}
	for _, c := range cases {
		t.Run(c.tag, func(t *testing.T) {
			col := base
			applyColumnAnnotation(&col, annotation{tag: c.tag, args: c.args})
			if col != c.want {
				t.Errorf("got %+v want %+v", col, c.want)
			}
		})
	}
}
