//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what spec310 — 3.1 의미로 검증한다: type 목록과 "null", 숫자 exclusiveMinimum, const는 통과, 3.0식 불리언 exclusiveMinimum은 OAV-001
package openapi

import (
	"reflect"
	"testing"
)

func TestSpec310(t *testing.T) {
	for _, c := range []struct {
		schema string
		want   []string
	}{
		{`{type: [string, "null"], maxLength: 3}`, []string{}},
		{`{type: number, exclusiveMinimum: 0}`, []string{}},
		{`{const: 1, examples: [1]}`, []string{}},
		{`{type: number, minimum: 0, exclusiveMinimum: true}`, []string{"6:35 OAV-001"}},
	} {
		src := "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths: {}\ncomponents:\n  schemas:\n    A: " + c.schema + "\n"
		doc, _ := Parse("api.yaml", []byte(src))
		if got := diagLines(spec310("api.yaml", doc.T)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.schema, got, c.want)
		}
	}
}
