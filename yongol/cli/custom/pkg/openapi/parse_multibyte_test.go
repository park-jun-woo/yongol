//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what Parse 다바이트 — 한글 키·값 뒤의 오류는 바이트 열에(루트 파일·외부 $ref 파일 모두, 검증·확장·$ref·타입 오류)
package openapi

import (
	"reflect"
	"strings"
	"testing"
)

// TestParseMultibyte puts Korean keys and values before each kind of
// error on the same line. yaml and kin-openapi count those columns in
// characters; the diagnostics count bytes (a Hangul syllable is three).
// Each expected column is written as characters + 2 per Hangul syllable
// before it.
func TestParseMultibyte(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []string
	}{
		{"validation and extension", `openapi: 3.1.0
info: {title: 한글 제목, version: "1", x-yongol-한: 1}
paths: {}
components:
  schemas:
    S: {description: 설명, type: strin}
    T:
      type: object
      properties:
        이름: {type: strin}
`, []string{"2:44 OAV-002", "6:30 OAV-001", "10:18 OAV-001"}},
		{"ref", `openapi: 3.1.0
info: {title: t, version: "1"}
paths: {}
components:
  schemas:
    "가나": {$ref: '#/nope'}
`, []string{"6:16 OAP-003"}},
		{"wrong type", `openapi: 3.1.0
info: {title: t, version: "1"}
paths: {}
components:
  schemas:
    S: {description: 설명, maxLength: -1}
`, []string{"6:30 OAP-002"}},
	}
	for _, c := range cases {
		_, ds := Parse("api.yaml", []byte(c.src))
		if got := diagLines(ds); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, ds, c.want)
		}
	}

	dir := t.TempDir()
	writeFile(t, dir, "api/common/user.yaml", "User:\n  type: object\n  properties:\n    이름: {description: 사용자 이름, type: strin}\n")
	src := strings.Replace(validDoc, "'#/components/schemas/User'", "'./common/user.yaml#/User'", 1)
	_, ds := ParseFile(writeFile(t, dir, "api/openapi.yaml", "# 한글 주석\n"+src))
	if len(ds) != 1 || !strings.HasSuffix(ds[0].File, "user.yaml") || diagLines(ds)[0] != "4:45 OAV-001" {
		t.Errorf("external file: %v", ds)
	}
}
