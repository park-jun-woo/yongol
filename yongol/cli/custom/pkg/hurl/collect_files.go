//ff:func feature=hurl type=parser control=sequence
//ff:what collectFiles — 폴더 아래(하위 폴더 포함) .hurl 파일을 이름 순으로. 읽지 못한 곳은 HUP-001, 남은 .feature 파일은 HUP-004
package hurl

import (
	"io/fs"
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// collectFiles lists every .hurl file under dir, sub-directories included,
// in lexical order. Every directory or entry that cannot be read gives a
// HUP-001 diagnostic instead of being skipped silently, and so does every
// Gherkin .feature file left beside the tests (HUP-004): yongol reads only
// .hurl files, so its scenarios would never run.
func collectFiles(dir string) ([]string, []diagnostic.Diagnostic) {
	var files []string
	var diags []diagnostic.Diagnostic
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			diags = append(diags, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Code: CodeRead, Level: diagnostic.LevelCheck, Message: err.Error()})
			return nil
		}
		switch {
		case d.IsDir():
		case isHurlFile(d.Name()):
			files = append(files, path)
		case isFeatureFile(d.Name()):
			diags = append(diags, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Code: CodeFeatureFile, Level: diagnostic.LevelCheck, Message: "Gherkin .feature file is not read: yongol runs only .hurl tests", Advice: "Rewrite the scenarios as .hurl requests and asserts, then delete the .feature file"})
		}
		return nil
	})
	return files, diags
}
