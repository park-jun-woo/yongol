//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestGeneratedAPIKey — 생성한 백엔드의 API 키 코드: 발급한 키의 꼴과 해시, DB 없이 정해지는 판정(없음·꼴 틀림·저장소 장애와 그 기록), 같은 이름의 사용자 쿼리, 패닉 기록에 요청의 비밀이 없음, 권한 대안, CSRF를 건너뛸 요청
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestGeneratedAPIKey(t *testing.T) {
	if testing.Short() {
		t.Skip("generated integration")
	}
	for _, bin := range []string{"oapi-codegen", "sqlc"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin)
		}
	}
	fs, dir := backendFullstack(t)
	auth := fs.Manifest.Manifest.Backend.Auth
	auth.Mode, auth.UserTable, auth.APIKey = "cookie", "users", &manifest.APIKey{Prefix: "shop_", Table: "api_keys"}
	spec := strings.Replace(officeOpenAPI, "      operationId: ListUsers\n", "      operationId: ListUsers\n      security: [{bearerAuth: []}, {apiKey: [\"a\", \"b\"]}, {apiKey: [\"c\"]}]\n", 1)
	spec = strings.Replace(spec, "  securitySchemes:\n", "  securitySchemes:\n    apiKey: {type: apiKey, in: header, name: X-API-Key}\n", 1)
	doc := fs.Apps["back-office"].OpenAPI
	doc.T = loadOpenAPI(t, spec)
	if err := os.WriteFile(doc.File, []byte(spec), 0600); err != nil {
		t.Fatal(err)
	}
	// A query may have any name, also one the key lookup would like.
	if err := os.WriteFile(filepath.Join(fs.SpecsDir, "dbs", "main", "models", "user", "claims.sql"), []byte("-- name: APIKeyClaims :many\nSELECT id FROM users;\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := generateBackend(fs, dir); err != nil {
		t.Fatal(err)
	}
	const check = `package middleware
import ("bytes"; "context"; "log/slog"; "net/http"; "crypto/sha256"; "encoding/hex"; "net/http/httptest"; "strings"; "testing"
 "github.com/gin-gonic/gin"; "github.com/jackc/pgx/v5/pgxpool"; "github.com/tangine/tangine/go/pkg/tangine"
 "example.com/be/internal/apikey"; "example.com/be/internal/model")
func TestAPIKey(t *testing.T){
 ctx:=tangine.NewContext()
 if err:=apikey.New(ctx,tangine.Backing{tangine.OutSpec{Name:"key",Path:[]string{"key"}},tangine.OutSpec{Name:"hash",Path:[]string{"hash"}}});err!=nil{t.Fatal(err)}
 v,_:=ctx.Get("key"); key,_:=v.(string); h,_:=ctx.Get("hash")
 sum:=sha256.Sum256([]byte(key))
 if !strings.HasPrefix(key,"shop_")||len(key)!=69||h!=hex.EncodeToString(sum[:]){t.Fatal(key,h)}
 pool,err:=pgxpool.New(context.Background(),"postgres://nobody@127.0.0.1:1/none?sslmode=disable")
 if err!=nil{t.Fatal(err)}
 defer pool.Close()
 model.Init(pool)
 for _,tc:=range []struct{name string;values []string;presented,failed bool}{
 {"none",nil,false,false},{"empty",[]string{""},true,false},{"short",[]string{key[:68]},true,false},{"other prefix",[]string{"x"+key},true,false},{"twice",[]string{key,key},true,false},{"no database",[]string{key},true,true},
 }{
 r:=httptest.NewRequest("GET","/",nil)
 for _,v:=range tc.values{r.Header.Add("X-API-Key",v)}
 _,presented,valid,err:=APIKey(r,"X-API-Key")
 if presented!=tc.presented||valid||(err!=nil)!=tc.failed{t.Error(tc.name,presented,valid,err)}
 }
 var logs bytes.Buffer
 slog.SetDefault(slog.New(slog.NewTextHandler(&logs,nil)))
 w:=httptest.NewRecorder()
 c,_:=gin.CreateTestContext(w)
 c.Request=httptest.NewRequest("GET","/",nil)
 c.Request.Header.Set("X-API-Key",key)
 if _,done:=judgeKey(c,keyOps["ListUsers"]);!done||c.Writer.Status()!=http.StatusServiceUnavailable||!strings.Contains(logs.String(),"API key")||strings.Contains(logs.String(),key[5:]){t.Error("store failure:",c.Writer.Status(),logs.String())}
 op:=keyOps["ListUsers"]
 if len(keyOps)!=1||!op.token{t.Fatal(keyOps)}
 for scopes,want:=range map[string]bool{"":false,"a":false,"a b":true,"c":true,"b d":false}{
 var held []any
 for _,s:=range strings.Fields(scopes){held=append(held,s)}
 if op.allows(map[string]any{"scopes":held})!=want{t.Error(scopes)}
 }
 gin.SetMode(gin.TestMode)
 e:=gin.New(); has:=false
 e.GET("/admin/users",func(c *gin.Context){has=HasKey(c)}); e.GET("/admin/status",func(c *gin.Context){has=HasKey(c)})
 for _,tc:=range []struct{path,key string;want bool}{{"/admin/users","x",true},{"/admin/users","",false},{"/admin/status","x",false}}{
 r:=httptest.NewRequest("GET",tc.path,nil)
 if tc.key!=""{r.Header.Set("X-API-Key",tc.key)}
 has=false; e.ServeHTTP(httptest.NewRecorder(),r)
 if has!=tc.want{t.Error(tc)}
 }
}`
	if err := os.WriteFile(filepath.Join(dir, "internal", "middleware", "key_test.go"), []byte(check), 0600); err != nil {
		t.Fatal(err)
	}
	placeFile(t, "recovery_test.go.txt", filepath.Join(dir, "cmd", "recovery_test.go"))
	cmd := exec.Command("go", "test", "-mod=mod", "./internal/middleware", "./cmd")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
