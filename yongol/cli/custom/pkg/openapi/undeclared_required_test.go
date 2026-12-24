//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what undeclaredRequired — properties에 없는 required 이름은 그 항목 자리에 OAV-005, allOf로 합친 이름·감싼 스키마의 이름·property 없는 조각은 통과
package openapi

import (
	"slices"
	"testing"
)

func TestUndeclaredRequired(t *testing.T) {
	head := "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths: {}\ncomponents:\n  schemas:\n"
	for name, c := range map[string]struct {
		schemas string
		want    []string
	}{
		"dangling": {"    User:\n      type: object\n      required: [name, emial]\n      properties:\n        name: {type: string}\n", []string{"8:24 OAV-005"}},
		"nested": {"    User:\n      type: object\n      properties:\n        address:\n          type: object\n          required:\n            - zip\n          properties:\n            city: {type: string}\n", []string{"12:15 OAV-005"}},
		"declared": {"    User:\n      type: object\n      required: [name]\n      properties:\n        name: {type: string}\n", []string{}},
		"allOf": {"    Base:\n      type: object\n      properties:\n        id: {type: string}\n    User:\n      allOf:\n        - $ref: '#/components/schemas/Base'\n        - type: object\n          required: [id, name]\n          properties:\n            name: {type: string}\n", []string{}},
		"oneOf member": {"    Login:\n      type: object\n      properties:\n        code: {type: string}\n        backup: {type: string}\n      oneOf:\n        - required: [code]\n        - required: [backup]\n", []string{}},
		"fragment": {"    OnlyRequired:\n      required: [x]\n", []string{}},
	} {
		if got := codeLines(head+c.schemas, CodeRequiredUndeclared); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}
