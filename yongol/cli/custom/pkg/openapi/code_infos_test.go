//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what CodeInfos — codes.yaml이 규격·접두사·순서대로 겹침 없이 코드를 담고, 생성물이 최신이며, 상수를 빠짐없이 쓰고, 예(bad)는 그 코드를 내고 고친 예(good)는 진단이 없다
package openapi

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfos(t *testing.T) {
	infos := CodeInfos()
	gen, err := os.ReadFile("codes_gen.go")
	if err != nil || string(diagnostic.GenerateCodes("openapi", infos)) != string(gen) {
		t.Errorf("codes_gen.go is stale (diagnostic.GenerateCodes): %v", err)
	}
	if errs := diagnostic.CheckCodeUse(infos, "."); len(errs) != 0 {
		t.Errorf("code use: %v", errs)
	}
	var got []string
	for _, c := range infos {
		got = append(got, c.Code)
		if err := diagnostic.CheckCode(c.Code, c.Level); err != nil || !strings.HasPrefix(c.Code, "OA") || c.Retired || c.Example.Bad == "" || c.Fix == "" {
			t.Errorf("%s: err %v, info %+v", c.Code, err, c)
		}
		if c.Code == CodeRead {
			continue
		}
		parse := func(src string) []diagnostic.Diagnostic {
			_, ds := Parse("api/openapi.yaml", []byte(src))
			return ds
		}
		if c.Code == CodeOperationIDApps {
			parse = func(src string) []diagnostic.Diagnostic { return CheckApps(exampleApps(t, src)) }
		}
		if c.Code == CodeKeySecurity {
			parse = func(src string) []diagnostic.Diagnostic {
				doc, ds := Parse("api/openapi.yaml", []byte(src))
				return append(ds, CheckManifest(doc, &manifest.Manifest{Backend: manifest.Backend{Auth: &manifest.Auth{APIKey: &manifest.APIKey{}}}})...)
			}
		}
		bad, good := parse(c.Example.Bad), parse(c.Example.Good)
		if !slices.ContainsFunc(bad, func(d diagnostic.Diagnostic) bool { return d.Code == c.Code }) || len(good) != 0 {
			t.Errorf("%s: bad example gives %v, good example gives %v", c.Code, bad, good)
		}
	}
	if want := []string{"OAP-001", "OAP-002", "OAP-003", "OAP-004", "OAP-005", "OAV-001", "OAV-002", "OAV-003", "OAV-004", "OAV-005", "OAV-006", "OAV-007", "OAV-008", "OAV-009", "OAL-001", "OAL-002", "OAMFV-001"}; !slices.Equal(got, want) {
		t.Errorf("codes %v, want %v (P, V, L in order, by number, no repeats, none skipped)", got, want)
	}
	if _, ds := ParseFile(t.TempDir()); len(ds) != 1 || ds[0].Code != CodeRead {
		t.Errorf("folder as file: %v", ds)
	}
}
