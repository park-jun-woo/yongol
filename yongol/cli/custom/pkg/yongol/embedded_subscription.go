//ff:func feature=orchestrator type=parser control=iteration dimension=1
//ff:what embeddedSubscription — 앱 custom/pkg의 Go 패키지가 내장하는 subscriptions/*.md만 구독 원문으로 구분한다
package yongol

import (
	"go/build"
	"path"
	"path/filepath"
	"strings"
)

func embeddedSubscription(root, file string) bool {
	if filepath.Base(filepath.Dir(file)) != "subscriptions" || filepath.Ext(file) != ".md" {
		return false
	}
	dir := filepath.Dir(filepath.Dir(file))
	rel, err := filepath.Rel(root, dir)
	app, sub, _ := strings.Cut(filepath.ToSlash(rel), "/")
	if err != nil || app == "dbs" || app == "internal" || !strings.HasPrefix(sub, "custom/pkg/") {
		return false
	}
	pkg, err := build.ImportDir(dir, build.ImportComment)
	if err != nil {
		return false
	}
	name := "subscriptions/" + filepath.Base(file)
	for _, pattern := range pkg.EmbedPatterns {
		if ok, _ := path.Match(pattern, name); ok {
			return true
		}
	}
	return false
}
