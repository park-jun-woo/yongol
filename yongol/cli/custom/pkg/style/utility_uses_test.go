//ff:func feature=style type=test control=iteration dimension=1
//ff:what utilityUses — 바탕이 "-키"로 끝나거나(불투명도·음수 부호 무시) 변형이 키·@키·"-키"이면 키를 쓴다
package style

import "testing"

func TestUtilityUses(t *testing.T) {
	cases := []struct {
		u    Utility
		key  string
		want bool
	}{
		{Utility{Base: "bg-primary"}, "primary", true},
		{Utility{Base: "bg-primary/50"}, "primary", true},
		{Utility{Base: "-mt-gap"}, "gap", true},
		{Utility{Base: "p-4", Variants: []string{"md"}}, "md", true},
		{Utility{Base: "flex", Variants: []string{"@lg"}}, "lg", true},
		{Utility{Base: "hidden", Variants: []string{"max-sm"}}, "sm", true},
		{Utility{Base: "bg-primaryx"}, "primary", false},
		{Utility{Base: "primary"}, "primary", false},
		{Utility{Base: "p-4", Variants: []string{"hover", "mdx"}}, "md", false},
	}
	for _, tc := range cases {
		if got := utilityUses(tc.u, tc.key); got != tc.want {
			t.Errorf("utilityUses(%+v, %q) = %v, want %v", tc.u, tc.key, got, tc.want)
		}
	}
}
