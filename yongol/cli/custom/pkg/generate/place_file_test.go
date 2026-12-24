//ff:func feature=generate type=test-helper control=sequence
//ff:what placeFile — testdata의 파일 하나를 생성한 모듈 안에 옮긴다
package generate

import (
	"path/filepath"
	"testing"
)

// placeFile copies the file name of testdata to dst.
func placeFile(t *testing.T, name, dst string) {
	t.Helper()
	if err := copyFile(filepath.Join("testdata", name), dst); err != nil {
		t.Fatal(err)
	}
}
