//ff:func feature=cli type=test-helper control=iteration dimension=1
//ff:what assertSameSources — 새 파일과 사라진 파일을 포함해 생성 모듈을 바이트 단위로 비교한다
package cli_test

import (
	"bytes"
	"io/fs"
	"os"
	"testing"
)

func assertSameSources(t *testing.T, a, b string) {
	t.Helper()
	left, right := os.DirFS(a), os.DirFS(b)
	for range 2 {
		err := fs.WalkDir(left, ".", func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			x, err := fs.ReadFile(left, path)
			if err != nil {
				return err
			}
			y, err := fs.ReadFile(right, path)
			if err != nil {
				return err
			}
			if !bytes.Equal(x, y) {
				t.Errorf("different generated file %s", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		left, right = right, left
	}
}
