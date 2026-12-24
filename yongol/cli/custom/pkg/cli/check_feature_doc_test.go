//ff:func feature=cli type=test control=sequence
//ff:what checkFeatureDoc — app 폴더에 잠금 없음은 Check만, 깨진 잠금은 그 진단, 맞는 잠금은 대조 0, Check 오류가 있으면 잠금을 보지 않는다
package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckFeatureDoc(t *testing.T) {
	app := filepath.Join(writeTree(t, goodSpecs), "shop")
	doc, diags := features.ParseDir(app, "")
	if !diagnostic.Generable(diags) {
		t.Fatal(diags)
	}
	if got := checkFeatureDoc(app, doc); !diagnostic.Generable(got) {
		t.Fatalf("no lock: %v", got)
	}
	lock := filepath.Join(app, features.LockName)
	if err := os.WriteFile(lock, []byte("nope: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkFeatureDoc(app, doc); diagnostic.Generable(got) {
		t.Fatal("broken lock: want a check diagnostic")
	}
	if err := os.WriteFile(lock, features.MarshalLock(features.Hash(doc)), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkFeatureDoc(app, doc); !diagnostic.Generable(got) {
		t.Fatalf("matching lock: %v", got)
	}
	bad, _ := features.ParsePath(writeTree(t, map[string]string{"f.yaml": "features: []\n"}) + "/f.yaml")
	if got := checkFeatureDoc(app, bad); diagnostic.Generable(got) {
		t.Fatal("no features: want FTV")
	}
}
