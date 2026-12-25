//ff:func feature=cli type=test control=sequence
//ff:what auditFiles — 숨김·빈 파일을 포함한 전체 재귀, slash 경로 정렬, 소문자 SHA-256
package cli

import (
	"slices"
	"testing"
)

func TestAuditFiles(t *testing.T) {
	dir := writeTree(t, map[string]string{"b": "abc", "a/z": "", "a.txt": "abc", ".hidden": "abc", "한글/x": "abc", ".env.example": "abc"})
	got, err := auditFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	const abc = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	want := []auditFile{
		{Path: ".env.example", SHA256: abc},
		{Path: ".hidden", SHA256: abc},
		{Path: "a.txt", SHA256: abc},
		{Path: "a/z", SHA256: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{Path: "b", SHA256: abc},
		{Path: "한글/x", SHA256: abc},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}
