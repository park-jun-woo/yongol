//ff:func feature=features type=parser control=selection
//ff:what ParsePath — features 카탈로그를 읽는다: .yaml 파일이면 ParseFile(다른 확장자는 FTP-010), 폴더면 안의 .yaml 파일을 모두 합친다
package features

import (
	"os"
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParsePath reads the features catalog at path: one file, or a folder
// whose .yaml files (sub-directories included) are merged into one
// Document (see parseFolder). A file may have any name and place, but its
// extension must be .yaml (FTP-010; .yml is refused too). A path that
// cannot be read is FTP-001. Whether path is a specs folder (it holds
// manifest.yaml) is for the caller to decide (ParseDir); a folder given
// here is a features folder, so a manifest.yaml in it is FTP-011.
func ParsePath(path string) (*Document, []diagnostic.Diagnostic) {
	info, err := os.Stat(path)
	switch {
	case err != nil:
		return nil, []diagnostic.Diagnostic{readDiag(path, err.Error(), "")}
	case info.IsDir():
		return parseFolder(path)
	case !isYAMLFile(filepath.Base(path)):
		return nil, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeFileExt, Message: "features catalog file " + filepath.Base(path) + " does not end in .yaml", Advice: "rename the catalog file to end in .yaml (and the features path in manifest.yaml, if it names the file)"}}
	default:
		return ParseFile(path)
	}
}
