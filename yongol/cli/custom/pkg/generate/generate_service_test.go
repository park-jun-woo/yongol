//ff:func feature=generate type=test control=iteration dimension=1
//ff:what generateService 시험 — server.go, app마다 op 파일(그 app의 api 패키지, 업무 있음·없음·트랜잭션), 처리기 파일(app 접두사, 문서 있음·없음·트랜잭션, 같은 handle 두 app), 쓰기 실패는 오류
package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateService(t *testing.T) {
	dir := t.TempDir()
	ops := []apiOp{
		{Name: "GetMe", Responses: []apiResponse{{200, "GetMe200JSONResponse", true}, {401, "GetMe401JSONResponse", true}}},
		{Name: "Logout", Responses: []apiResponse{{204, "Logout204Response", false}}},
		{Name: "Ping"},
		{Name: "Signup", Responses: []apiResponse{{201, "Signup201JSONResponse", true}}},
		{Name: "Todo"},
	}
	flows := map[string]flowRef{
		"GetMe":  {Import: "m/internal/tangdown/shop/services/account", Alias: "flowGetMe", Func: "GetMe"},
		"Logout": {Import: "m/internal/tangdown/shop/services/auth", Alias: "flowLogout", Func: "Logout"},
		"Ping":   {Import: "m/internal/tangdown/shop/services", Alias: "flowPing", Func: "Ping"},
		"Signup": {Import: "m/internal/tangdown/shop/services/auth", Alias: "flowSignup", Func: "Signup", Tx: true},
		"OnDone": {Import: "m/internal/tangdown/shop/services/jobs", Alias: "flowOnDone", Func: "OnDone"},
		"OnPaid": {Import: "m/internal/tangdown/shop/services/jobs", Alias: "flowOnPaid", Func: "OnPaid", Tx: true},
	}
	subs := []subscribeData{{"job.done", "OnDone", "ShopOnDone"}, {"order.paid", "OnPaid", "ShopOnPaid"}, {"x.y", "OnLost", "ShopOnLost"}}
	admin := backendApp{Name: "admin", Pkg: "admin", Ops: []apiOp{{Name: "ListUsers"}},
		Flows: map[string]flowRef{"OnDone": {Import: "m/internal/tangdown/admin/services", Alias: "flowOnDone", Func: "OnDone"}},
		Subs:  []subscribeData{{"job.done", "OnDone", "AdminOnDone"}}}
	apps := []backendApp{admin, {Name: "shop", Pkg: "shop", Ops: ops, Flows: flows, Subs: subs}}
	if err := generateService(dir, "m", apps); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"server.go":          "type Server struct{}",
		"op_getme.go":        "return reply[api.GetMe401JSONResponse](failed)",
		"op_logout.go":       "return api.Logout204Response{}, nil",
		"op_ping.go":         `writeDirect(ctx, "Ping", 204, nil)`,
		"op_signup.go":       "model.Tx(fc.Context",
		"op_todo.go":         `api "m/internal/api/shop"`,
		"op_listusers.go":    `api "m/internal/api/admin"`,
		"sub_shopondone.go":  "func (s *Server) ShopOnDone(ctx context.Context, msg []byte) error",
		"sub_shoponpaid.go":  "return model.Tx(fc.Context",
		"sub_shoponlost.go":  `fmt.Errorf("ShopOnLost: no TANGDOWN handler document")`,
		"sub_adminondone.go": `flowOnDone "m/internal/tangdown/admin/services"`,
	}
	for f, s := range want {
		src, err := os.ReadFile(filepath.Join(dir, "internal", "service", f))
		if err != nil || !strings.Contains(string(src), s) {
			t.Errorf("%s: want %q (%v)\n%s", f, s, err, src)
		}
	}
	if err := generateService(writeTree(t, map[string]string{"internal/service": "x"}), "m", apps); err == nil {
		t.Error("server.go: want a write error")
	}
	if err := generateService(writeTree(t, map[string]string{"internal/service/op_getme.go/x": "x"}), "m", apps); err == nil {
		t.Error("op file: want a write error")
	}
	if err := generateService(writeTree(t, map[string]string{"internal/service/sub_shopondone.go/x": "x"}), "m", apps); err == nil {
		t.Error("handler file: want a write error")
	}
}
