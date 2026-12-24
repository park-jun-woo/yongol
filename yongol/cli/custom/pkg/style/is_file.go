//ff:func feature=style type=util control=sequence
//ff:what isFile — 경로에 일반 파일이 있는가
package style

import "os"

// isFile reports whether path names an existing regular file.
func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
