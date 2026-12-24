//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what Parse 위치 — 오류마다 원문 파일·줄·열(검증 오류는 그 키, $ref 오류는 쓰는 곳, YAML 오류는 줄)
package openapi

import (
	"reflect"
	"strings"
	"testing"
)

// TestParsePositions breaks validDoc one way at a time and checks where
// each diagnostic lands. The expected positions were read off the source
// by hand (1-based line:col of the offending key or value).
func TestParsePositions(t *testing.T) {
	cases := []struct {
		name     string
		old, new string
		want     []string
	}{
		{"extra sibling", "      operationId: GetUser", "      operationID: GetUser", []string{"8:7 OAV-001"}},
		{"bad parameter type", "            type: integer", "            type: intger", []string{"15:13 OAV-001"}},
		{"bad property type", "          type: string", "          type: strin", []string{"30:11 OAV-001"}},
		{"missing version", `  version: "1"`, "", []string{"2:1 OAV-001"}},
		{"path without slash", "  /users/{id}:", "  users/{id}:", []string{"5:1 OAV-001"}},
		{"bad pattern", "          maxLength: 20", "          pattern: '('", []string{"31:11 OAV-001"}},
		{"unknown extension", "x-yongol-token-type: mfa_pending", "x-yongol-tokentype: mfa_pending", []string{"9:7 OAV-002"}},
		{"dangling ref", "#/components/schemas/User", "#/components/schemas/Usr", []string{"22:17 OAP-003"}},
		{"missing file", "'#/components/schemas/User'", "'./common.yaml#/User'", []string{"22:17 OAP-003"}},
		{"remote file", "'#/components/schemas/User'", "'https://example.com/u.yaml#/User'", []string{"22:17 OAP-003"}},
		{"syntax", "          maxLength: 20", "          maxLength: [20", []string{"32:0 OAP-002"}},
		{"wrong type", "          maxLength: 20", "          maxLength: -1", []string{"31:11 OAP-002"}},
		{"duplicate key", "      required: [name]", "      type: object", []string{"27:0 OAP-002"}},
	}
	dir := t.TempDir()
	for _, c := range cases {
		src := strings.Replace(validDoc, c.old, c.new, 1)
		if src == validDoc {
			t.Fatalf("%s: %q not in validDoc", c.name, c.old)
		}
		path := writeFile(t, dir, c.name+".yaml", src) // names have spaces: kin-openapi escapes them
		_, ds := ParseFile(path)
		if len(ds) > 0 && ds[0].File != path {
			t.Errorf("%s: file %q, want %q", c.name, ds[0].File, path)
		}
		if got := diagLines(ds); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, ds, c.want)
		}
	}
}
