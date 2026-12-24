//ff:func feature=cli type=command control=sequence
//ff:what checkFeatureDoc — 파싱된 features 카탈로그에 Check, app 폴더에 .yongol이 있으면 잠금 대조까지
package cli

import (
	"os"
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkFeatureDoc runs features.Check on doc and, when it found nothing
// at check level and the app folder appDir holds a .yongol lock (one
// lock per app, beside its catalog), compares the lock
// (features.ParseLockFile, VerifyLock).
func checkFeatureDoc(appDir string, doc *features.Document) []diagnostic.Diagnostic {
	diags := features.Check(doc)
	lockPath := filepath.Join(appDir, features.LockName)
	_, err := os.Stat(lockPath)
	ctx := tangine.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	ctx.Set("lockFound", err == nil)
	ctx.Set("valid", diagnostic.Generable(diags))
	ctx.Set("validLock", false)
	var lock *features.Lock
	var issues []diagnostic.Diagnostic
	actions["parseLock"] = func() error {
		lock, issues = features.ParseLockFile(lockPath)
		ctx.Set("validLock", diagnostic.Generable(issues))
		return nil
	}
	actions["compareLock"] = func() error { issues = features.VerifyLock(doc, lock); return nil }
	if err := check.InspectLock(ctx, nil); err != nil {
		panic(err)
	}
	return append(diags, issues...)
}
