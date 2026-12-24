//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestGeneratedMFA — 다 이은 2단계 로그인은 생성되고, 인증 방식 셋마다 생성한 미들웨어가 토큰 종류를 지키며, yongol/mfa의 Funcs가 검사용 목록과 같고, 코드를 확인하는 업무는 트랜잭션을 열지 않는다
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestGeneratedMFA(t *testing.T) {
	if testing.Short() {
		t.Skip("generated backend")
	}
	for _, bin := range []string{"sqlc", "oapi-codegen"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin)
		}
	}
	var fs *yongol.Fullstack
	var dir string
	for _, mode := range []string{"bearer", "cookie", "hybrid"} {
		fs, dir = mfaFullstack(t, nil)
		fs.Manifest.Manifest.Backend.Auth.Mode = mode
		if err := generateBackend(fs, dir); err != nil {
			t.Fatal(err)
		}
		placeFile(t, "mfa_middleware_test.go.txt", filepath.Join(dir, "internal", "middleware", "mfa_test.go"))
		placeFile(t, "mfa_test.go.txt", filepath.Join(dir, "internal", "mfa", "mfa_test.go"))
		goIn(t, dir, []string{"MODE=" + mode}, "test", "-mod=mod", "./internal/middleware", "./internal/mfa")
	}

	pkgs, diags := custom.ParseDir(dir)
	i := slices.IndexFunc(pkgs, func(p custom.Package) bool { return strings.HasSuffix(p.Path, "internal/mfa") })
	j := slices.IndexFunc(fs.Custom, func(p custom.Package) bool { return p.Path == "yongol/mfa" })
	if i < 0 || j < 0 {
		t.Fatalf("packages: %d, %d; %v", i, j, diags)
	}
	same := func(a, b custom.Func) bool {
		return a.Name == b.Name && a.Kind == b.Kind && slices.Equal(a.In, b.In) && slices.Equal(a.Out, b.Out)
	}
	if !slices.EqualFunc(pkgs[i].Funcs, fs.Custom[j].Funcs, same) {
		t.Errorf("generated Funcs %+v, checked as %+v", pkgs[i].Funcs, fs.Custom[j].Funcs)
	}

	for op, tx := range map[string]bool{"login": false, "verifymfa": false, "usebackupcode": false, "regeneratebackupcodes": false, "disabletotp": false, "starttotp": true, "confirmtotp": true} {
		src, err := os.ReadFile(filepath.Join(dir, "internal", "service", "op_"+op+".go"))
		if err != nil || strings.Contains(string(src), "model.Tx(") != tx {
			t.Errorf("%s: transaction is not %v (%v)", op, tx, err)
		}
	}
}
