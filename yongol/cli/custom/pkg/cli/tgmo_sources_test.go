//ff:func feature=cli type=test control=sequence
//ff:what tgmoSources — 깨끗하면 DDL 테이블·OpenAPI·클레임을 그대로, PG·OA·MF check 진단이 있으면 그 SSOT 것만 nil(lint·교차 코드는 막지 않는다)
package cli

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTgmoSources(t *testing.T) {
	m := &manifest.Manifest{}
	m.Backend.Auth = &manifest.Auth{Claims: map[string]manifest.Claim{"UserID": {Key: "user_id", Type: "int64"}}}
	fs := &yongol.Fullstack{Manifest: &manifest.Document{Manifest: m}}
	tables := map[string][]schema.Table{"main": {{Name: "users"}}}
	apis := map[string]*openapi.Document{"": {}}
	clean := []diagnostic.Diagnostic{{Level: diagnostic.LevelLint, Code: "PGL-001"}, {Level: diagnostic.LevelCheck, Code: "MOPGV-001"}}
	dt, da, dc := tgmoSources(fs, clean, tables, apis)
	if len(dt) != 1 || len(da) != 1 || len(dc) != 1 {
		t.Fatalf("clean: %v %v %v", dt, da, dc)
	}
	pg := []diagnostic.Diagnostic{{Level: diagnostic.LevelCheck, Code: "PGP-001"}}
	if dt, da, dc := tgmoSources(fs, pg, tables, apis); dt != nil || len(da) != 1 || len(dc) != 1 {
		t.Errorf("PG broken: %v %v %v", dt, da, dc)
	}
	oa := []diagnostic.Diagnostic{{Level: diagnostic.LevelCheck, Code: openapi.CodeSpec}}
	if dt, da, dc := tgmoSources(fs, oa, tables, apis); len(dt) != 1 || da != nil || len(dc) != 1 {
		t.Errorf("OA broken: %v %v %v", dt, da, dc)
	}
	mf := []diagnostic.Diagnostic{{Level: diagnostic.LevelCheck, Code: manifest.CodeClaim}}
	if dt, da, dc := tgmoSources(fs, mf, tables, apis); len(dt) != 1 || len(da) != 1 || dc != nil {
		t.Errorf("MF broken: %v %v %v", dt, da, dc)
	}
	if _, _, dc := tgmoSources(&yongol.Fullstack{}, nil, nil, nil); dc != nil {
		t.Errorf("no manifest: %v", dc)
	}
}
