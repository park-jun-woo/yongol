//ff:func feature=orchestrator type=test control=selection
//ff:what ParseAll 시험 — 순수 백엔드 예시를 진단 없이 공용 칸과 app 칸에 읽고, 프런트엔드가 켜지면 app의 Style·STML도 읽는다
package yongol

import "testing"

func TestParseAll(t *testing.T) {
	fs := ParseAll(writeTree(t, accountFiles))
	if len(fs.ParseDiagnostics) != 0 {
		t.Fatalf("diagnostics: %v", fs.ParseDiagnostics)
	}
	app := fs.Apps["account"]
	db := fs.Databases["main"]
	switch {
	case fs.Manifest == nil || len(fs.Apps) != 1 || app == nil:
		t.Fatalf("manifest or apps: %+v", fs)
	case app.Features == nil || app.OpenAPI == nil || app.Frontend != nil || app.Style != nil:
		t.Fatalf("app: %+v", app)
	case db == nil || len(db.Tables) != 1 || len(db.Queries) != 1:
		t.Fatalf("database: %+v", db)
	case len(app.Services.Docs) != 1 || len(fs.Custom) != 1 || len(app.HurlFiles) != 1:
		t.Fatalf("services, custom or hurl: %+v %+v", app, fs.Custom)
	case fs.Presences[KindModels] != SSOTPopulated || app.Presences[KindStyle] != SSOTAbsent:
		t.Fatalf("presences: %v %v", fs.Presences, app.Presences)
	}
	on := ParseAll(writeTree(t, withFiles(map[string]string{
		"manifest.yaml":               backendManifest + onFrontend,
		"account/style.css":           "@import \"tailwindcss\";\n",
		"account/frontend/index.html": "<main></main>\n",
	})))
	if a := on.Apps["account"]; a == nil || a.Style == nil || a.Frontend == nil {
		t.Fatalf("frontend on: %+v", on.Apps)
	}
}
