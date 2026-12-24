//ff:func feature=external type=util control=iteration dimension=1
//ff:what writeFiles — 생성 파일을 출력 폴더에 쓴다(폴더를 만들고 같은 이름은 덮는다), 파일 이름순
package external

import (
	"os"
	"path/filepath"
	"sort"
)

// writeFiles writes files into the folder out, creating it; a file of the
// same name is overwritten. Names are written in order.
func writeFiles(out string, files map[string][]byte) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(out, name), files[name], 0o644); err != nil {
			return err
		}
	}
	return nil
}
