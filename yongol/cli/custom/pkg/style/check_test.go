//ff:func feature=style type=test control=iteration dimension=1
//ff:what Check — 규칙 표 전체를 거쳐 코드·수준·validate 단계로 진단을 만들고 위치 순으로 정렬하는가
package style

import (
	"slices"
	"testing"
)

func TestCheck(t *testing.T) {
	shared := "@import \"tailwindcss\";\n@theme {\n  --color-*: initial;\n  --color-ink: #000000;\n  --color-paper: #ffffff;\n}\n@layer components {\n  .btn { @apply bg-paper text-ink; }\n}\n"
	cases := []struct {
		name string
		set  *Set
		want []string
	}{
		{"clean", rbSet(t, shared), nil},
		{"violations in position order", rbSet(t, "@theme {\n  --brand: red;\n  --color-a: red;\n}\n@layer components {\n  .Btn { @apply p-4 p-4; }\n}\n"), []string{
			"CSL-005 lint validate specs/style.css 0:0",
			"CSV-001 check validate specs/style.css 0:0",
			"CSV-002 check validate specs/style.css 2:3",
			"CSV-003 check validate specs/style.css 3:14",
			"CSV-007 check validate specs/style.css 6:3",
			"CSL-003 lint validate specs/style.css 6:21",
		}},
	}
	for _, tc := range cases {
		if got := rbDiagStrings(Check(tc.set), "."); !slices.Equal(got, tc.want) {
			t.Errorf("%s:\n got %q\nwant %q", tc.name, got, tc.want)
		}
	}
}
