//ff:func feature=cli type=test control=iteration dimension=1
//ff:what tangdownLocale 시험 — manifest 없음은 MFP-001, backend.tangdown 없음은 MFV-060(둘 다 언어 ""), 쓴 값은 그대로
package cli

import (
	"strings"
	"testing"
)

func TestTangdownLocale(t *testing.T) {
	if got, diags := tangdownLocale(t.TempDir()); got != "" || len(diags) != 1 || diags[0].Code != "MFP-001" {
		t.Errorf("no manifest: %q %v", got, diags)
	}
	noKey := writeTree(t, map[string]string{"manifest.yaml": strings.Replace(goodManifest, "  tangdown: ko\n", "", 1)})
	if got, diags := tangdownLocale(noKey); got != "" || len(diags) != 1 || diags[0].Code != "MFV-060" {
		t.Errorf("no backend.tangdown: %q %v", got, diags)
	}
	for _, want := range []string{"en", "ja"} {
		dir := writeTree(t, map[string]string{"manifest.yaml": strings.Replace(goodManifest, "  tangdown: ko\n", "  tangdown: "+want+"\n", 1)})
		if got, diags := tangdownLocale(dir); got != want || diags != nil {
			t.Errorf("backend.tangdown %s: %q %v", want, got, diags)
		}
	}
}
