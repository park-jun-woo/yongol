//ff:func feature=style type=parser control=sequence
//ff:what strayFiles — 폴더 하나의 읽지 않는 style.css(check)와, frontend 폴더일 때의 DESIGN.md(lint)를 알린다
package style

import (
	"path/filepath"

	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// strayFiles reports the unread design files of one directory: style.css
// when it is not the app's sheet, and DESIGN.md when legacy (a frontend
// directory).
func strayFiles(dir string, legacy bool, read map[string]bool) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	if path := filepath.Join(dir, LegacyFile); judge(policy.CheckingCSL001, map[string]any{"frontend": legacy, "exists": isFile(path)}) {
		diags = append(diags, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelLint, Code: CodeLegacy, Message: "DESIGN.md is no longer read", Advice: "move tokens to @theme and components to @layer components of style.css; service name and logo go to manifest metadata"})
	}
	if path := filepath.Join(dir, FileName); !read[path] && isFile(path) {
		diags = append(diags, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeNotRead, Message: "style.css here is not read: it is not the app's style.css", Advice: "move its content into style.css in the app folder (specs/<app>/style.css) and remove this file"})
	}
	return diags
}
