//ff:func feature=opencli type=test control=iteration dimension=1
//ff:what checkFlags — 옵션명 구분 문자, 단축키 ASCII 범위, 내장 및 중복 선언 회귀 방지
package opencli

import (
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestCheckFlags(t *testing.T) {
	cmd := Command{}
	for _, name := range []string{"", "-bad", "a b", "a\tb", "a\nb", "a\rb", "a=b", "help", "version"} {
		if err := cmd.checkFlags([]spec.FlagItem{{Name: name}}); err == nil {
			t.Errorf("accepted flag %q", name)
		}
	}
	for _, alias := range []string{"", " ", "-", "=", "h", "v", "한", "ab", "\x7f"} {
		if err := cmd.checkFlags([]spec.FlagItem{{Name: "out", Aliases: []string{alias}}}); err == nil {
			t.Errorf("accepted alias %q", alias)
		}
	}
	if err := cmd.checkFlags([]spec.FlagItem{{Name: "save-to", Aliases: []string{"!"}}, {Name: "read", Aliases: []string{"~"}}}); err != nil {
		t.Fatal(err)
	}
	if err := cmd.checkFlags([]spec.FlagItem{{Name: "a", Aliases: []string{"a", "b"}}}); err == nil {
		t.Fatal("multiple aliases accepted")
	}
}
