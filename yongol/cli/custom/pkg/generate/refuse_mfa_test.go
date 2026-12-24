//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestRefuseMFA — 덜 이어진 2단계 로그인(do 하나가 빠짐, OpenAPI 계약 없음, DB 없음)은 생성하지 않는다
package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestRefuseMFA(t *testing.T) {
	for op, name := range map[string]string{"Login": "Next", "StartTotp": "Start", "ConfirmTotp": "Confirm", "UseBackupCode": "UseBackupCode"} {
		fs, _ := mfaFullstack(t, func(specs string) {
			file := filepath.Join(specs, "shop", "services", "auth", op+".md")
			if err := os.Rename(file, file+".off"); err != nil {
				t.Fatal(err)
			}
		})
		if err := refuseMFA(fs, manifest.Resolve(fs.Manifest.Manifest)); err == nil || !strings.HasSuffix(strings.Split(err.Error(), ";")[0], "yongol/mfa."+name) {
			t.Errorf("without %s: %v", op, err)
		}
	}
	fs, _ := mfaFullstack(t, nil)
	fs.Custom = append(fs.Custom, custom.Package{Path: "internal/mfa"})
	if err := refuseMFA(fs, manifest.Resolve(fs.Manifest.Manifest)); err == nil || !strings.Contains(err.Error(), "rename the user package") {
		t.Errorf("user package: %v", err)
	}
	fs.Custom = fs.Custom[:len(fs.Custom)-1]
	m := fs.Manifest.Manifest
	eff := manifest.Resolve(m)
	if err := refuseMFA(fs, eff); err != nil {
		t.Errorf("complete: %v", err)
	}
	if err := generateMFA(t.TempDir(), "example.org/shop", m, eff, false); err == nil {
		t.Error("no database: no error")
	}
	m.Backend.Controller, m.Backend.ControllerList = manifest.ControllerAsyncAPI, nil
	if err := refuseMFA(fs, manifest.Resolve(m)); err == nil || !strings.Contains(err.Error(), "openapi") {
		t.Errorf("no openapi: %v", err)
	}
	off := false
	m.Backend.Auth.MFA.Enabled = &off
	if err := refuseMFA(fs, manifest.Resolve(m)); err != nil {
		t.Errorf("off: %v", err)
	}
}
