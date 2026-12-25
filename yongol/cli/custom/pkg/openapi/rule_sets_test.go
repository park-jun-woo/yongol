//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what ruleSets — 지원 버전은 3.1.0 하나이고 그 세트는 spec, extensions, path-param-repeat, path-param-conflict, required-undeclared, error-body-missing, error-body-fields, password-min-length, email-format, token-type, observe 규칙 순서다
package openapi

import (
	"slices"
	"testing"
)

func TestRuleSets(t *testing.T) {
	sets := ruleSets()
	if len(sets) != 1 {
		t.Fatalf("versions: %v", supportedVersions())
	}
	var names []string
	for _, r := range sets["3.1.0"] {
		names = append(names, r.name)
	}
	if want := []string{"spec", "extensions", "path-param-repeat", "path-param-conflict", "required-undeclared", "error-body-missing", "error-body-fields", "password-min-length", "email-format", "token-type", "observe"}; !slices.Equal(names, want) {
		t.Errorf("3.1.0 rules: %v, want %v", names, want)
	}
}
