//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestMergeCustomModules — 생성기 모듈 보호와 체크섬 및 제외 목록 승계
package generate

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMergeCustomModules(t *testing.T) {
	const core = "github.com/tangine/tangine/go"
	const sum = "example.org/dep v1.2.0 h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n"
	for _, tc := range []struct {
		line string
		ok   bool
	}{
		{"replace " + core + " => ../../engine", true},
		{"replace " + core + " => ../../other", false},
		{"replace " + core + " v1.2.0 => ../../other", false},
		{"exclude " + core + " v1.2.0", false},
		{"toolchain go1.28.0", false},
		{"go 1.30.0", false},
	} {
		root := writeTree(t, map[string]string{"api/custom/go.mod": "module local\nexclude example.org/dep v1.1.0\n" + tc.line + "\n", "api/custom/go.sum": sum, "backend/go.mod": "module local\ngo 1.27.5\n"})
		out := filepath.Join(root, "backend")
		target := filepath.Join(out, "go.mod")
		if err := os.WriteFile(target, []byte("module local\ngo 1.27.5\nreplace "+core+" => "+filepath.Join(root, "engine")+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
		project := &yongol.Fullstack{SpecsDir: root, Manifest: &manifest.Document{Manifest: &manifest.Manifest{}}, Apps: map[string]*yongol.App{"api": {}}}
		err := mergeCustomModules(project, out)
		if (err == nil) != tc.ok {
			t.Fatalf("%s: %v", tc.line, err)
		}
		if !tc.ok {
			continue
		}
		b, err := os.ReadFile(target)
		if err != nil || strings.Contains(string(b), root) || !strings.Contains(string(b), "../engine") || !strings.Contains(string(b), "exclude example.org/dep v1.1.0") {
			t.Fatalf("%s: %v", b, err)
		}
		b, err = os.ReadFile(filepath.Join(out, "go.sum"))
		if err != nil || string(b) != sum {
			t.Fatalf("%s: %v", b, err)
		}
	}

	// A generator built from released modules has no local tangine: the consumer's checkout is used, a swapped version is not.
	for line, ok := range map[string]bool{
		"replace " + core + " => ../../engine":            true,
		"replace " + core + " v1.0.2 => ../../engine":     false,
		"replace " + core + " => example.org/fork v1.0.2": false,
	} {
		root := writeTree(t, map[string]string{"api/custom/go.mod": "module local\n" + line + "\n", "backend/go.mod": "module local\ngo 1.27.5\nrequire " + core + " v1.0.2\n"})
		out := filepath.Join(root, "backend")
		project := &yongol.Fullstack{SpecsDir: root, Manifest: &manifest.Document{Manifest: &manifest.Manifest{}}, Apps: map[string]*yongol.App{"api": {}}}
		if err := mergeCustomModules(project, out); (err == nil) != ok {
			t.Fatalf("released generator, %s: %v", line, err)
		}
		b, err := os.ReadFile(filepath.Join(out, "go.mod"))
		if err != nil || strings.Contains(string(b), core+" => ./../engine") != ok {
			t.Fatalf("released generator, %s: %s %v", line, b, err)
		}
	}
}
