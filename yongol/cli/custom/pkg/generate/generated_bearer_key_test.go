//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestGeneratedBearerKey — backend.auth.api_key의 키를 Bearer로 받는 op: 발급한 키와 base64url 키의 꼴을 알고, 키가 든 요청만 CSRF를 건너뛰며, 조회는 테이블이 맡는다
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestGeneratedBearerKey(t *testing.T) {
	if testing.Short() {
		t.Skip("generated backend")
	}
	for _, bin := range []string{"oapi-codegen", "sqlc"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin)
		}
	}
	fs, dir := backendFullstack(t)
	auth := fs.Manifest.Manifest.Backend.Auth
	auth.Mode, auth.UserTable, auth.APIKey = "cookie", "users", &manifest.APIKey{Prefix: "shop_", Table: "api_keys"}
	spec := strings.Replace(officeOpenAPI, "      operationId: ListUsers\n", "      operationId: ListUsers\n      security: [{bearerAuth: []}, {key: []}]\n", 1)
	spec = strings.Replace(spec, "  securitySchemes:\n", "  securitySchemes:\n    key: {type: http, scheme: bearer, bearerFormat: shop_}\n", 1)
	doc := fs.Apps["back-office"].OpenAPI
	doc.T = loadOpenAPI(t, spec)
	if err := os.WriteFile(doc.File, []byte(spec), 0600); err != nil {
		t.Fatal(err)
	}
	block, own := auth.APIKey, fs.Custom
	auth.APIKey, fs.Custom = nil, []custom.Package{{Path: "internal/apikey"}}
	if err := checkAuthPackages(fs); err == nil {
		t.Error("a user package internal/apikey beside the generated one: want an error")
	}
	auth.APIKey, fs.Custom = block, own
	if err := generateBackend(fs, dir); err != nil {
		t.Fatal(err)
	}
	const check = `package middleware
import ("context"; "net/http/httptest"; "strings"; "testing"
 "github.com/gin-gonic/gin"; "github.com/tangine/tangine/go/pkg/tangine"
 "example.com/be/internal/apikey")
func TestBearerKey(t *testing.T){
 if apikey.Lookup==nil{t.Fatal("the table lookup is not set")}
 apikey.Lookup=func(context.Context,string)(map[string]any,error){return map[string]any{"id":int64(1)},nil}
 ctx:=tangine.NewContext()
 if err:=apikey.New(ctx,tangine.Backing{tangine.OutSpec{Name:"key",Path:[]string{"key"}},tangine.OutSpec{Name:"hash",Path:[]string{"hash"}}});err!=nil{t.Fatal(err)}
 v,_:=ctx.Get("key"); key,_:=v.(string)
 gin.SetMode(gin.ReleaseMode)
 e:=gin.New(); has:=false
 e.GET("/admin/users",func(c *gin.Context){has=HasKey(c)})
 for _,tc:=range []struct{header string;has,valid bool}{{"Bearer "+key,true,true},{"Bearer shop_"+strings.Repeat("A",43),true,true},{"Bearer shop_x",true,false},{"Bearer a.b.c",false,false},{key,false,false},{"",false,false}}{
 r:=httptest.NewRequest("GET","/admin/users",nil)
 if tc.header!=""{r.Header.Set("Authorization",tc.header)}
 has=false; e.ServeHTTP(httptest.NewRecorder(),r)
 _,presented,valid,err:=APIKey(r,"Authorization")
 if has!=tc.has||presented!=tc.has||valid!=tc.valid||err!=nil{t.Error(tc.header[:min(len(tc.header),12)],has,presented,valid,err)}
 }
}`
	if err := os.WriteFile(filepath.Join(dir, "internal", "middleware", "key_test.go"), []byte(check), 0600); err != nil {
		t.Fatal(err)
	}
	goIn(t, dir, nil, "test", "-mod=mod", "./internal/middleware")
	goIn(t, dir, nil, "vet", "-mod=mod", "./internal/...", "./cmd")
}
