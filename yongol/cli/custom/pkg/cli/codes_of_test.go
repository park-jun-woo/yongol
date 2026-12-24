//ff:func feature=cli type=test control=iteration dimension=1
//ff:what codesOf — schema codes.yaml을 ddl(PG)·models(MO)로 나누고 tangdown는 YG만(tangdown 자체 TG 코드는 codes.yaml에 없다), 교차 패키지는 제 네 글자 접두사 코드만
package cli

import (
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodesOf(t *testing.T) {
	for name, prefixes := range map[string]string{"ddl": "PG", "models": "MO", "features": "FT"} {
		codes := codesOf(findSSOT(name))
		if len(codes) == 0 {
			t.Errorf("%s: no codes", name)
		}
		if bad := slices.IndexFunc(codes, func(c diagnostic.CodeInfo) bool { return c.Code[:2] != prefixes }); bad >= 0 {
			t.Errorf("%s: %s", name, codes[bad].Code)
		}
	}
	seen := map[string]bool{}
	for _, c := range codesOf(findSSOT("tangdown")) {
		seen[c.Code[:2]] = true
	}
	if seen["TG"] || !seen["YG"] { // tangdown's own TG codes are not in codes.yaml
		t.Errorf("tangdown prefixes %v", seen)
	}
	for i := range crosses {
		s := &crosses[i]
		codes := codesOf(s)
		if len(codes) == 0 {
			t.Errorf("%s: no codes", s.Name)
		}
		if bad := slices.IndexFunc(codes, func(c diagnostic.CodeInfo) bool { return codePrefix(c.Code) != s.Prefixes[0] }); bad >= 0 {
			t.Errorf("%s: %s", s.Name, codes[bad].Code)
		}
	}
}
