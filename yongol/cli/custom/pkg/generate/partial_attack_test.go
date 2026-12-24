//ff:func feature=generate type=test control=sequence
//ff:what TestPartialAttack — 영문 사안의 부분 반박 강도를 Go 생성물이 보존한다
package generate

import (
	"regexp"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestPartialAttack(t *testing.T) {
	const src = "## tangdown:Subject\n- this document is `Read` of `word`\n\n" +
		"## tangdown:See\n- see `expression` from `tangstd/expression`\n\n" +
		"## tangdown:Rules\n- `candidate` uses `expression`.`IsTrue` with {value: true}\n- `weak` uses `expression`.`IsTrue` with {value: true}\n\n" +
		"## tangdown:Cases\n- in case of `reading`\n  1. `candidate` is a general rule\n  2. `weak` is a counter rule\n  3. `weak` attacks `candidate` with force 0.42\n"
	d, ds := tangdown.Parse("services/word/Read.md", []byte(src), tangdown.KindFlow, "en")
	if len(ds) > 0 {
		t.Fatal(ds)
	}
	d.OpenCLI = true
	if ds := tangdown.CheckDocument(d); len(ds) != 0 {
		t.Fatal(ds)
	}
	docs := []*tangdown.Document{d}
	code, err := generatePackage(docs, "word", t.TempDir(), "example.org/m", "cli", map[string][]*tangdown.Document{"word": docs})
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`\.Attacks\([^,]+, 0\.42\)`).MatchString(code) {
		t.Fatal("missing partial attack", strings.Count(code, ".Attacks("))
	}
}
