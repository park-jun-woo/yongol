//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what readImagesDir — images 폴더를 읽는다: 세트 이름의 파일은 크기까지 읽고, 그 밖의 항목(하위 폴더는 끝에 /)은 이름 순으로 모은다
package manifest

import (
	"os"
	"path/filepath"
	"slices"
)

// readImagesDir lists the metadata.images folder dir into b: a file with
// a name of BrandImages is read (readBrandImage), every other entry is a
// stray name (a sub-folder with a trailing /), in name order. A folder
// that cannot be listed sets DirProblem.
func readImagesDir(b *brandFiles, dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		b.DirProblem = err.Error()
		return
	}
	names := brandImageNames()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		b.Entries = append(b.Entries, name)
		if !slices.Contains(names, name) {

			continue
		}
		b.Images[name] = readBrandImage(filepath.Join(dir, name))
	}
}
