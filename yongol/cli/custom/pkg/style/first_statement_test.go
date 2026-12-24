//ff:func feature=style type=test control=iteration dimension=1
//ff:what firstStatement — 위치가 토큰·컴포넌트·다크 변형 모두보다 앞일 때만 참인가
package style

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFirstStatement(t *testing.T) {
	src := "@import \"tailwindcss\";\n@custom-variant dark (&:where(.dark, .dark *));\n@theme {\n  --color-a: #fff;\n}\n@layer components {\n  .btn { @apply bg-a; }\n}\n"
	s := mustParse(t, src)
	cases := []struct {
		name string
		s    *Sheet
		pos  diagnostic.Pos
		want bool
	}{
		{"import first", s, s.Imports[0].Pos, true},
		{"after the dark variant", s, diagnostic.Pos{Line: 2, Col: 2}, false},
		{"at the token", s, diagnostic.Pos{Line: 4, Col: 3}, false},
		{"after the only token", mustParse(t, "@theme {\n  --color-a: #fff;\n}\n"), diagnostic.Pos{Line: 9}, false},
		{"after the component", mustParse(t, "@layer components {\n  .btn { @apply p-1; }\n}\n"), diagnostic.Pos{Line: 2, Col: 4}, false},
		{"before the component", mustParse(t, "@layer components {\n  .btn { @apply p-1; }\n}\n"), diagnostic.Pos{Line: 2, Col: 2}, true},
		{"empty sheet", mustParse(t, ""), diagnostic.Pos{Line: 1, Col: 1}, true},
	}
	for _, tc := range cases {
		if got := firstStatement(tc.s, tc.pos); got != tc.want {
			t.Errorf("%s: firstStatement(%d:%d) = %v, want %v", tc.name, tc.pos.Line, tc.pos.Col, got, tc.want)
		}
	}
}
