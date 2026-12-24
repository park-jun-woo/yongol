//ff:func feature=style type=test control=iteration dimension=1
//ff:what sheets — 앱 시트가 있으면 그 하나를, 없으면 아무것도 돌려주지 않는가
package style

import (
	"slices"
	"testing"
)

func TestSheets(t *testing.T) {
	app := &Sheet{File: "specs/style.css"}
	cases := []struct {
		name string
		set  *Set
		want []*Sheet
	}{
		{"app sheet", &Set{Shared: app}, []*Sheet{app}},
		{"empty", &Set{}, nil},
	}
	for _, tc := range cases {
		if got := sheets(tc.set); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
