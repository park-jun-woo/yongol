//ff:func feature=openapi type=test control=sequence
//ff:what Parse $ref — 내부·외부 파일 $ref를 풀고 참조 이름을 남기며, 외부 요소의 위치는 그 파일, 외부 파일 안 오류도 그 파일에
package openapi

import (
	"strings"
	"testing"
)

func TestParseRefs(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "api/common/user.yaml", "User:\n  type: object\n  properties:\n    tag:\n      $ref: '#/Tag'\nTag:\n  type: string\n  maxLength: 9\n")
	src := strings.Replace(validDoc, "'#/components/schemas/User'", "'./common/user.yaml#/User'", 1)
	main := writeFile(t, dir, "api/openapi.yaml", src)
	doc, ds := ParseFile(main)
	if len(ds) != 0 {
		t.Fatalf("diags: %v", ds)
	}
	ref := doc.T.Paths.Value("/users/{id}").Get.Responses.Value("200").Value.Content.Get("application/json").Schema
	if ref.Ref != "./common/user.yaml#/User" {
		t.Errorf("ref name: %q", ref.Ref)
	}
	tag := ref.Value.Properties["tag"]
	if tag.Ref != "#/Tag" || tag.Value.MaxLength == nil || *tag.Value.MaxLength != 9 {
		t.Errorf("nested ref: %+v", tag)
	}
	loc := tag.Value.Origin.Fields.Get("maxLength")
	if got := PosOf(&loc); !strings.HasSuffix(got.File, "user.yaml") || got.Line != 8 || got.Col != 3 {
		t.Errorf("external position: %+v", got)
	}
	writeFile(t, dir, "api/common/user.yaml", "User:\n  type: object\n  properties:\n    n: {type: strin}\n")
	_, ds = ParseFile(main)
	if len(ds) != 1 || !strings.HasSuffix(ds[0].File, "user.yaml") || ds[0].Line != 4 || ds[0].Code != CodeSpec {
		t.Errorf("error in external file: %v", ds)
	}
}
