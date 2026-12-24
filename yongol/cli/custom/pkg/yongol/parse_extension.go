//ff:func feature=orchestrator type=parser control=sequence
//ff:what parseExtension — 공통 CLI와 소비자의 사안을 같은 패키지로 읽는다
package yongol

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/internal/check/gate"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func (fs *Fullstack) parseExtension(m *manifest.Manifest, eff *manifest.Effective) {
	fail := func(msg string) {
		fs.ParseDiagnostics = append(fs.ParseDiagnostics, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: filepath.Join(fs.SpecsDir, manifestFile)}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: manifest.CodeRead, Message: "extends: " + msg})
	}
	base := filepath.Join(fs.SpecsDir, m.Extends)
	ctx := tangine.NewContext()
	ctx.Set("controller", eff.Controller)
	ctx.Set("absolute", filepath.IsAbs(m.Extends))
	ctx.Set("base", base)
	ctx.Set("root", filepath.Clean(fs.SpecsDir))
	if v, _ := gate.CheckingTemplatePath(ctx, nil); v <= 0 {
		fail("expected a relative path to an OpenCLI template")
		return
	}
	names := manifest.AppDirs(base)
	ctx.Set("apps", len(names))
	ctx.Set("manifest", presenceOf(filepath.Join(base, manifestFile)) != SSOTAbsent)
	if v, _ := gate.CheckingSingleTemplate(ctx, nil); v <= 0 {
		fail("expected one app in a template without a manifest at " + base)
		return
	}
	name := names[0]
	dir := filepath.Join(fs.SpecsDir, name)
	localNames := manifest.AppDirs(fs.SpecsDir)
	localName := name
	if len(localNames) > 0 {
		localName = localNames[0]
	}
	ctx.Set("apps", len(localNames))
	ctx.Set("local", localName)
	ctx.Set("name", name)
	ctx.Set("features", presenceOf(filepath.Join(dir, eff.Features)) != SSOTAbsent)
	ctx.Set("api", presenceOf(filepath.Join(dir, "api")) != SSOTAbsent)
	if v, _ := gate.CheckingExtensionLayout(ctx, nil); v <= 0 {
		fail("provide only services for inherited app " + name)
		return
	}
	parent := &Fullstack{SpecsDir: base}
	app := parseApp(parent, name, m, eff)
	fs.Apps[name] = app
	fs.ParseDiagnostics = append(fs.ParseDiagnostics, parent.ParseDiagnostics...)
	if app.Services == nil {
		return
	}
	root := ""
	if app.OpenCLI != nil {
		root = app.OpenCLI.Info.Binary
		app.bindBinary(m.Metadata.Name)
		app.OpenCLI.Info.Version = m.Metadata.Version
	}
	local, ds := parseServices(dir, m)
	fs.ParseDiagnostics = append(fs.ParseDiagnostics, ds...)
	seen := map[string]bool{}
	for _, d := range app.Services.Docs {
		rel, _ := filepath.Rel(filepath.Join(base, name), d.Path)
		seen[rel] = true
		d.MountedDir = filepath.Dir(filepath.Join(dir, rel))
	}
	for _, d := range local.Docs {
		rel, _ := filepath.Rel(dir, d.Path)
		if seen[rel] {
			fail("duplicate service " + rel)
			continue
		}
		d.MountedDir = filepath.Dir(d.Path)
		app.Services.Docs = append(app.Services.Docs, d)
	}
	hosts := make(map[string]string)
	fs.readAppHosts(filepath.Join(base, name), m.Backend.Module, hosts)
	fs.readAppHosts(dir, m.Backend.Module, hosts)
	fs.bindHosts(app, map[string]string{root: filepath.Dir(base)}, hosts)
}
