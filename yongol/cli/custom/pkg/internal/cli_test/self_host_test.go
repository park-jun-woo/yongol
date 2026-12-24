//ff:func feature=cli type=test control=sequence
//ff:what TestSelfHost — 기존 실행 파일 없이 명세로 시작해 세 세대의 산출물 전체가 같은지 확인한다
package cli_test

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/generate"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestSelfHost(t *testing.T) {
	if flag.Arg(0) != "" {
		t.Skip("external CLI comparison")
	}
	dir, err := filepath.Abs("../../../../..")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "manifest.yaml")); os.IsNotExist(err) {
		t.Skip("requires the yongol specification above custom/pkg")
	}
	fs := yongol.ParseAll(dir)
	if len(fs.ParseDiagnostics) > 0 {
		t.Fatal(fs.ParseDiagnostics)
	}
	for _, app := range fs.Apps {
		if ds := tangdown.CheckFuncs(app.Services, fs.Custom); len(ds) > 0 {
			t.Fatal(ds)
		}
	}
	if ds := generate.Check(fs); len(ds) > 0 {
		t.Fatal(ds)
	}
	root := t.TempDir()
	first := filepath.Join(root, "A")
	if err := generate.Generate(fs, first); err != nil {
		t.Fatal(err)
	}
	hostStep(t, filepath.Join(first, "backend"), "go", "mod", "tidy")
	for _, generation := range []string{"B", "C"} {
		next := filepath.Join(root, generation)
		src := filepath.Join(first, "backend")
		bin := filepath.Join(first, "yongl")
		hostStep(t, src, "go", "build", "-o", bin, "./cmd/yongl")
		hostStep(t, dir, bin, "gen", dir, next)
		assertSameSources(t, src, filepath.Join(next, "backend"))
		first = next
	}
}
