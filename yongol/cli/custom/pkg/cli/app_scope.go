//ff:func feature=cli type=util control=iteration dimension=1
//ff:what appScope — app 하나의 검사 문을 여닫을 진단: 다른 app 폴더 안의 진단을 뺀 것(공용 manifest·dbs·internal 진단은 남는다)
package cli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// appScope keeps the diagnostics of diags that bear on the app folder
// <specs>/<app>: every one except those whose file lies in another app
// folder of apps. The shared SSOTs (manifest.yaml, dbs/, internal/) stay,
// so a broken shared SSOT still holds back every app, while a broken
// document of one app never holds back another.
func appScope(diags []diagnostic.Diagnostic, specs, app string, apps []string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, d := range diags {
		if owner := appOf(specs, d.File, apps); owner != "" && owner != app {
			continue
		}
		out = append(out, d)
	}
	return out
}
