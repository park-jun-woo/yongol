//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what Effective의 계약 판정(Has·Only·Mixed·Serves)과 기본값: 문자열·목록·생략·틀린 값
package manifest

import (
	"slices"
	"testing"
)

func TestEffectiveHas(t *testing.T) {
	for _, tc := range []struct {
		src, controller, framework string
		kinds                      []string
	}{
		{"{module: x}", "openapi", "gin", []string{"openapi"}},
		{"{controller: openapi}", "openapi", "gin", []string{"openapi"}},
		{"{controller: opencli}", "opencli", "cobra", []string{"opencli"}},
		{"{controller: typo}", "typo", "gin", []string{"openapi"}},
		{"{controller: [opencli]}", "opencli", "cobra", []string{"opencli"}},
		{"{controller: [opencli, openapi]}", "", "", []string{"openapi", "opencli"}},
		{"{controller: asyncapi}", "", "", []string{"asyncapi"}},
		{"{controller: [asyncapi, openapi]}", "", "", []string{"openapi", "asyncapi"}},
		{"{controller: [asyncapi, opencli]}", "", "", []string{"opencli", "asyncapi"}},
	} {
		e := testInput(t, "backend: "+tc.src+"\n").e
		if e.Controller != tc.controller || e.Framework != tc.framework || !slices.Equal(e.Controllers, tc.kinds) {
			t.Errorf("%s: %q %q %v", tc.src, e.Controller, e.Framework, e.Controllers)
		}
		mixed := tc.framework == ""
		serves := mixed && slices.Contains(tc.kinds, "opencli")
		if e.Serves() != serves || e.Mixed() != mixed || !e.Has(tc.kinds[0]) || e.Only(tc.kinds[0]) == mixed || e.Has("asyncapi") != slices.Contains(tc.kinds, "asyncapi") {
			t.Errorf("%s: mixed %v", tc.src, e.Mixed())
		}
	}
}
