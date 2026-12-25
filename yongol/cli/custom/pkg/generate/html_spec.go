//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what htmlSpec — HTML 문자열이 있는 명세만 임시 폴더에 원래 배치대로 사본을 만들어 그 경로를, 없으면 specPath를 그대로 준다
package generate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// htmlSpec returns the document to give oapi-codegen for specPath. A
// document without a text/html string, in its own file or in a file its
// $refs reach, is specPath itself. Otherwise every file is copied under a
// temporary folder at its absolute path, so relative $refs hold, with the
// strings bound as Go strings (markHTML). The folder is left in place.
// A document that does not load is left for oapi-codegen to report.
func htmlSpec(specPath string) (string, error) {
	abs, err := filepath.Abs(specPath)
	if err != nil {
		return "", err
	}
	files, err := specFiles(abs)
	if err != nil {
		return specPath, nil
	}
	marked := map[string]bool{}
	for path, data := range files {
		out, err := markHTML(data)
		if err != nil {
			return "", fmt.Errorf("%s: %w", path, err)
		}
		if out != nil {
			files[path], marked[path] = out, true
		}
	}
	if len(marked) == 0 {
		return specPath, nil
	}
	dir, err := os.MkdirTemp("", "yongol-openapi-")
	if err != nil {
		return "", err
	}
	for path, data := range files {
		to := filepath.Join(dir, strings.TrimPrefix(path, filepath.VolumeName(path)))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(to, data, 0o600); err != nil {
			return "", err
		}
	}
	spec := filepath.Join(dir, strings.TrimPrefix(abs, filepath.VolumeName(abs)))
	read, err := specFiles(spec)
	if err != nil {
		return "", fmt.Errorf("copy of %s: %w", specPath, err)
	}
	// An absolute $ref leaves the copy and reads the file without the mark.
	for path := range read {
		if marked[path] {
			return "", fmt.Errorf("%s: text/html string reached by an absolute $ref: use a relative one", path)
		}
	}
	return spec, nil
}
