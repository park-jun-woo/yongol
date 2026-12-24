//ff:func feature=features type=parser control=selection
//ff:what folderEntry — features 폴더의 파일 하나를 가른다: .yaml은 읽고, .md는 무시하고, manifest.yaml은 FTP-011, 그 밖은 FTP-012
package features

import (
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// folderEntry sorts one file of a features folder. A .yaml file is a
// catalog file (true). manifest.yaml is reserved for the specs folder, so
// a features folder holding it is FTP-011 and it is not read. A .md file
// (notes, a README) is ignored. Any other file, .yml included, is
// FTP-012: nothing in the folder is dropped silently.
func folderEntry(path string) (bool, []diagnostic.Diagnostic) {
	name := filepath.Base(path)
	switch {
	case name == manifestName:
		return false, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeFolderManifest, Message: "a features folder must not hold manifest.yaml: a folder with manifest.yaml is a specs folder", Advice: "give the features folder itself, or the specs folder (its manifest.yaml names the catalog); or move manifest.yaml out of the features folder"}}
	case isYAMLFile(name):
		return true, nil
	case filepath.Ext(name) == ".md":
		return false, nil
	default:
		return false, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeFolderStray, Message: "file in the features folder is neither a .yaml catalog file nor a .md note", Advice: "rename it to .yaml if it belongs to the catalog, or move it out of the features folder"}}
	}
}
