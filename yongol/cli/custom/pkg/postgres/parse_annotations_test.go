//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what parseAnnotations — @로 시작하는 주석만 표시로 읽고(태그·인자 소문자, @ 오프셋), key=value가 아닌 낱말은 PGP-006로 진단한다
package postgres

import (
	"fmt"
	"slices"
	"testing"
)

func TestParseAnnotations(t *testing.T) {
	cases := []struct {
		name, sql string
		tok       int
		want      string // fmt %v of the result
		diags     []string
	}{
		{"prose comment", "-- just text @x", 0, "[]", []string{}},
		{"empty comment", "--", 0, "[]", []string{}},
		{"argument without tag", "-- x=1", 0, "[]", []string{}},
		{"one tag", "-- @nullable", 0, "[{nullable map[] 3}]", []string{}},
		{"tag and keys lower-cased, value kept", "--   @Rename FROM=old to=New", 0, "[{rename map[from:old to:New] 5}]", []string{}},
		{"two tags", "-- @a x=1 @B", 0, "[{a map[x:1] 3} {b map[] 10}]", []string{}},
		{"value may contain =", "-- @cast using=a=b", 0, "[{cast map[using:a=b] 3}]", []string{}},
		{"stray words reported", "-- @a junk =v k=", 0, "[{a map[k:] 3}]", []string{
			"1:7 PGP-006 unexpected word junk in annotation comment: arguments are key=value",
			"1:12 PGP-006 unexpected word =v in annotation comment: arguments are key=value",
		}},
		{"block comment over lines", "/* @sensitive\n   @archived */", 0, "[{sensitive map[] 3} {archived map[] 17}]", []string{}},
		{"trailing comment after code", "SELECT 1; -- @x", 3, "[{x map[] 13}]", []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := testFile(t, c.sql)
			got := parseAnnotations(f, f.tokens[c.tok])
			if s := fmt.Sprintf("%v", got); s != c.want {
				t.Errorf("annotations = %s want %s", s, c.want)
			}
			if d := diagLines(f.diags); !slices.Equal(d, c.diags) {
				t.Errorf("diags = %q want %q", d, c.diags)
			}
		})
	}
}
