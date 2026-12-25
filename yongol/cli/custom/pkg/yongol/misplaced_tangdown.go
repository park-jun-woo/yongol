//ff:func feature=orchestrator type=parser control=iteration dimension=1
//ff:what misplacedTangdown — 내장 구독 원문을 검사하고 그 외의 TANGDOWN 명세는 services로 이동하도록 안내한다
package yongol

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/internal/check/gate"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func misplacedTangdown(specs string) []diagnostic.Diagnostic {
	var ds []diagnostic.Diagnostic
	scan := func(root string, isSpecs bool) {
		_ = filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
			if isSpecs && err == nil && e.IsDir() && path != root {
				rel, _ := filepath.Rel(root, path)
				if strings.HasPrefix(e.Name(), ".") {
					return filepath.SkipDir
				}
				rel = filepath.ToSlash(rel)
				app, sub, _ := strings.Cut(rel, "/")
				// Go test data of the app's own packages is neither a specification nor copied.
				if e.Name() == "testdata" && strings.HasPrefix(sub, "custom/pkg/") {
					return filepath.SkipDir
				}
				ctx := tangine.NewContext()
				ctx.Set("app", app)
				ctx.Set("folder", e.Name())
				ctx.Set("depth", strings.Count(rel, "/"))
				if v, _ := gate.CheckingServiceRoot(ctx, nil); v > 0 {
					return filepath.SkipDir
				}
			}
			if path == root && os.IsNotExist(err) {
				return nil
			}
			if err == nil && (!e.Type().IsRegular() || !strings.EqualFold(filepath.Ext(path), ".md")) {
				return nil
			}
			var data []byte
			if err == nil {
				data, err = os.ReadFile(path)
			}
			if err != nil {
				ds = append(ds, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: tangdown.CodeRead, Message: err.Error()})
				return nil
			}
			fence := ""
			for i, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSpace(line)
				if fence != "" {
					if strings.HasPrefix(line, fence) && strings.Trim(line, fence[:1]) == "" {
						fence = ""
					}
					continue
				}
				if strings.HasPrefix(line, "~~~") || strings.HasPrefix(line, "```") {
					fence = line[:len(line)-len(strings.TrimLeft(line, line[:1]))]
					continue
				}
				if !strings.HasPrefix(line, "## tangdown:") {
					continue
				}
				if isSpecs && embeddedSubscription(root, path) {
					ds = append(ds, checkSubscriptionResource(path, data)...)
				} else {
					ds = append(ds, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path, Line: i + 1, Col: 1}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: tangdown.CodeLayout, Message: "TANGDOWN specification outside app services/", Advice: "Move this document under <app>/services/."})
				}
				break
			}
			return nil
		})
	}
	scan(filepath.Clean(specs), true)
	abs, err := filepath.Abs(specs)
	if err == nil {
		scan(filepath.Join(filepath.Dir(abs), "pkg"), false)
	}
	return ds
}
