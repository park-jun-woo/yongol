//ff:func feature=generate type=util control=sequence
//ff:what copyFile — 파일 하나를 복사한다(대상 폴더를 만들고 덮어쓴다)
package generate

import (
	"os"
	"path/filepath"
)

// copyFile copies src to dst, creating dst's directory and overwriting
// dst.
func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}
