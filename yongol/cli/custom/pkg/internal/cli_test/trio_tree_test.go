//ff:func feature=cli type=test-helper control=iteration dimension=1
//ff:what trioTree — trioSpecs의 몇 곳을 고쳐(파일, 앞, 뒤를 되풀이해 적는다. 앞이 비면 파일을 뺀다) 임시 폴더에 쓴다
package cli_test

import (
	"maps"
	"strings"
	"testing"
)

// trioTree writes trioSpecs with the edits (file, from, to; repeated) to a
// new directory. An empty from leaves the file out; a from that is not in
// the file is an error of the test.
func trioTree(t *testing.T, edits ...string) string {
	t.Helper()
	specs := maps.Clone(trioSpecs)
	for i := 0; i+2 < len(edits); i += 3 {
		name, from, to := edits[i], edits[i+1], edits[i+2]
		if from == "" {
			delete(specs, name)
			continue
		}
		if !strings.Contains(specs[name], from) {
			t.Fatalf("%s has no %q", name, from)
		}
		specs[name] = strings.Replace(specs[name], from, to, 1)
	}
	for name, src := range specs {
		if strings.HasSuffix(name, ".md") {
			specs[name] = strings.ReplaceAll(src, "~", "`")
		}
	}
	return writeTree(t, specs)
}
