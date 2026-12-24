//ff:func feature=style type=parser control=sequence
//ff:what readSheet — 앱 시트 하나를 읽는다. 없으면 CSP-001(어떻게 고치는지 Advice)
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// readSheet parses the app's sheet at path. A missing sheet (or one that
// is not a regular file) is CSP-001 with advice; a sheet that cannot be
// read is CSP-001 from ParseFile.
func readSheet(path, advice string) (*Sheet, []diagnostic.Diagnostic) {
	if !isFile(path) {
		return nil, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeRead, Message: "style sheet not found", Advice: advice}}
	}
	return ParseFile(path)
}
