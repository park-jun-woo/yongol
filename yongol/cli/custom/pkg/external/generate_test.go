//ff:func feature=external type=test control=iteration dimension=1
//ff:what Generate 시험 — shop 생성물이 체크인한 internal/shop과 같고(-update로 다시 씀) 표식으로 시작, 건너뛴 operation을 알린다
package external

import (
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite internal/shop from testdata/shop.openapi.yaml")

// TestGenerateShop generates the shop fixture and compares it with the
// checked-in package internal/shop, which has its own tests calling the
// dos against an httptest server (go test -update rewrites it).
func TestGenerateShop(t *testing.T) {
	out := filepath.Join(t.TempDir(), "shop")
	if *update {
		out = filepath.Join("internal", "shop")
	}
	rep, err := Generate("testdata/shop.openapi.yaml", out)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Package != "shop" {
		t.Errorf("Package = %q", rep.Package)
	}
	want := []string{"ListOrders", "CreateOrder", "GetOrder", "ReplaceOrder", "CancelOrder"}
	if !reflect.DeepEqual(rep.Funcs, want) {
		t.Errorf("Funcs = %v, want %v", rep.Funcs, want)
	}
	if len(rep.Skipped) != 1 || !strings.Contains(rep.Skipped[0], "GET /ping: no operationId") {
		t.Errorf("Skipped = %v", rep.Skipped)
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		got, _ := os.ReadFile(filepath.Join(out, e.Name()))
		if !strings.HasPrefix(string(got), marker+"\n") {
			t.Errorf("%s does not start with the marker", e.Name())
		}
		golden, err := os.ReadFile(filepath.Join("internal", "shop", e.Name()))
		if err != nil || string(golden) != string(got) {
			t.Errorf("%s differs from internal/shop (go test -update): %v", e.Name(), err)
		}
	}
}
