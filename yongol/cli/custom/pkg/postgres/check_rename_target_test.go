//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what checkRenameTarget — @rename의 to=가 붙은 요소 이름과 다를 때만 PGP-006로 진단한다
package postgres

import (
	"slices"
	"testing"
)

func TestCheckRenameTarget(t *testing.T) {
	cases := []struct {
		name  string
		a     annotation
		diags []string
	}{
		{"rename without to", annotation{tag: "rename", args: map[string]string{"from": "old"}, offset: 3}, []string{}},
		{"rename to matches", annotation{tag: "rename", args: map[string]string{"from": "old", "to": "email"}, offset: 3}, []string{}},
		{"rename to differs", annotation{tag: "rename", args: map[string]string{"from": "old", "to": "mail"}, offset: 3}, []string{
			"1:4 PGP-006 @rename to=mail does not match the annotated name email",
		}},
		{"rename to empty differs", annotation{tag: "rename", args: map[string]string{"from": "old", "to": ""}, offset: 3}, []string{
			"1:4 PGP-006 @rename to= does not match the annotated name email",
		}},
		{"other tag with to", annotation{tag: "cast", args: map[string]string{"to": "mail"}, offset: 3}, []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := testFile(t, "-- @rename")
			checkRenameTarget(f, c.a, "email")
			if d := diagLines(f.diags); !slices.Equal(d, c.diags) {
				t.Errorf("diags = %q want %q", d, c.diags)
			}
		})
	}
}
