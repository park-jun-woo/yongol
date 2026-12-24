//ff:func feature=cli type=test control=iteration dimension=1
//ff:what manifestClaims — backend.auth.claims를 그대로, manifest·파싱 결과·auth가 없으면 nil
package cli

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestManifestClaims(t *testing.T) {
	claims := map[string]manifest.Claim{"UserID": {Key: "user_id", Type: "int64"}}
	m := &manifest.Manifest{}
	m.Backend.Auth = &manifest.Auth{Claims: claims}
	got := manifestClaims(&yongol.Fullstack{Manifest: &manifest.Document{Manifest: m}})
	if len(got) != 1 || got["UserID"] != claims["UserID"] {
		t.Errorf("claims: %v", got)
	}
	for name, fs := range map[string]*yongol.Fullstack{
		"no manifest": {},
		"not parsed":  {Manifest: &manifest.Document{}},
		"no auth":     {Manifest: &manifest.Document{Manifest: &manifest.Manifest{}}},
	} {
		if got := manifestClaims(fs); got != nil {
			t.Errorf("%s: %v", name, got)
		}
	}
}
