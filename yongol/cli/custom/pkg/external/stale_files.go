//ff:func feature=external type=util control=iteration dimension=1
//ff:what staleFiles — 출력 폴더에서 marker로 시작하지만 이번에 쓰지 않은 .go 파일(옛 import의 남은 do), 이름순
package external

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
)

// staleFiles lists the .go files of out whose first line is marker but
// that are not in files: dos of an earlier import of a changed document.
// They are reported, never removed. An unreadable folder or file is left
// out.
func staleFiles(out string, files map[string][]byte) []string {
	entries, err := os.ReadDir(out)
	if err != nil {
		return nil
	}
	var stale []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || files[name] != nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			continue
		}
		first, _, _ := bytes.Cut(data, []byte("\n"))
		if string(bytes.TrimSuffix(first, []byte("\r"))) == marker {
			stale = append(stale, filepath.Join(out, name))
		}
	}
	return stale
}
