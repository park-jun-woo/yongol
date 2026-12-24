//ff:func feature=features type=parser control=sequence
//ff:what folderFiles — features 폴더 아래(하위 폴더 포함) .yaml 파일을 경로 순으로. .md는 무시, manifest.yaml은 FTP-011, 그 밖의 파일은 FTP-012, 읽지 못한 곳은 FTP-001
package features

import (
	"io/fs"
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// folderFiles lists every .yaml file under dir, sub-directories included,
// in the order filepath.WalkDir visits them (lexical by name in each
// directory, a sub-directory's files at its place). folderEntry sorts each
// file: .md is ignored, manifest.yaml (FTP-011) and every other file
// (FTP-012) are reported, and every directory or entry that cannot be read
// gives FTP-001, so nothing is skipped silently.
func folderFiles(dir string) ([]string, []diagnostic.Diagnostic) {
	var files []string
	var diags []diagnostic.Diagnostic
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			diags = append(diags, readDiag(path, err.Error(), ""))
			return nil
		}
		if d.IsDir() {
			return nil
		}
		read, ds := folderEntry(path)
		diags = append(diags, ds...)
		if read {
			files = append(files, path)
		}
		return nil
	})
	return files, diags
}
