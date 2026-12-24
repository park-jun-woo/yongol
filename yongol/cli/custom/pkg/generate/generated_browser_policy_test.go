//ff:func feature=generate type=test control=sequence
//ff:what TestGeneratedBrowserPolicy — 생성 앱의 브라우저 방어, 요청 한도와 덜 이어진 MFA의 거절 확인(다 이은 것은 TestGeneratedMFA)
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestGeneratedBrowserPolicy(t *testing.T) {
	if testing.Short() {
		t.Skip("generated backend")
	}
	for _, bin := range []string{"sqlc", "oapi-codegen"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin)
		}
	}
	fs, dir := backendFullstack(t)
	b := &fs.Manifest.Manifest.Backend
	b.Auth.MFA = &manifest.MFA{}
	if err := generateBackend(fs, dir); err == nil || !strings.Contains(err.Error(), "yongol/mfa.Next") {
		t.Fatal(err)
	}
	b.Auth.MFA = nil
	b.Auth.Mode = "cookie"
	b.Auth.CSRF = &manifest.CSRF{HeaderName: "X-Check", CookieName: "__Host-Check", MaxAge: 300, ExemptPaths: []string{"/except"}}
	b.HTTP = &manifest.HTTP{BodyLimit: "3B", HeaderLimit: "1KiB", Overrides: map[string]*manifest.HTTPOverride{"Login": {BodyLimit: "4B"}}}
	b.SecurityHeaders = &manifest.SecurityHeaders{XFrameOptions: "SAMEORIGIN", HSTS: &manifest.HSTS{MaxAge: 31536000}}
	if err := generateBackend(fs, dir); err != nil {
		t.Fatal(err)
	}
	src := `package main
 import("testing";"strings";"net/http/httptest";"github.com/gin-gonic/gin")
 func TestProtection(t *testing.T){
 r:=gin.New()
 r.Use(browserPolicy)
 r.Any("/*path",func(c *gin.Context){if limitBody(c,"Login"){c.Status(204)}})
 rec:=httptest.NewRecorder()
 r.ServeHTTP(rec,httptest.NewRequest("GET","/",nil))
 if rec.Header().Get("X-Frame-Options")!="SAMEORIGIN"||rec.Header().Get("Strict-Transport-Security")!="max-age=31536000"{t.Fatal(rec.Header())}
 cookie:=rec.Result().Cookies()[0]
 if !cookie.Secure||cookie.MaxAge!=300||cookie.Name!="__Host-Check"{t.Fatal("cookie")}
 for _,tc:=range []struct{path string; valid bool; length int; expected int}{
 {"/",false,0,403},{"/except",false,0,204},{"/",true,4,204},{"/",true,5,413},{"/",true,1500,431},
 }{
 q:=httptest.NewRequest("POST",tc.path,strings.NewReader(strings.Repeat("a",tc.length)))
 q.ContentLength=-1
 q.Header.Set("X-Extra",strings.Repeat("x",tc.length))
 q.AddCookie(cookie)
 if tc.valid{q.Header.Set("X-Check",cookie.Value)}
 w:=httptest.NewRecorder()
 r.ServeHTTP(w,q)
 if w.Code!=tc.expected{t.Errorf("%+v: %d",tc,w.Code)}
 }
 }`
	if err := os.WriteFile(filepath.Join(dir, "cmd", "browser_test.go"), []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-mod=mod", "./cmd")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
}
