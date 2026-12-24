//ff:func feature=generate type=util control=iteration dimension=1
//ff:what cliApps — OpenCLI 계약이 있는 app만 추린다
package generate

// cliApps returns the apps of apps with an OpenCLI document: each gets a
// command entry point.
func cliApps(apps []backendApp) []backendApp {
	var out []backendApp
	for _, a := range apps {
		if a.App.OpenCLI != nil {
			out = append(out, a)
		}
	}
	return out
}
