//ff:func feature=manifest type=util control=sequence
//ff:what Resolve — Manifest에 기본값과 상속을 적용해 Effective를 만든다(기본값 규칙의 유일한 입구)
package manifest

// Resolve applies every default and inheritance rule of manifest.yaml.
// It is the only place defaults are decided (with defaults.go).
func Resolve(m *Manifest) *Effective {
	e := &Effective{
		Controllers:   resolveControllers(m.Backend),
		Title:         stringOr(m.Metadata.Title, m.Metadata.Name),
		Features:      stringOr(m.Features, DefaultFeatures),
		Lang:          stringOr(m.Backend.Lang, DefaultLang),
		CORS:          m.Backend.CORS != nil && boolOr(m.Backend.CORS.Enabled, false),
		FrontendStore: DefaultFrontendStore,
		Metrics:       true,
		MetricsPath:   DefaultMetricsPath,
		HTTPPort:      DefaultHTTPPort,
	}
	if !e.Mixed() {
		e.Controller = stringOr(m.Backend.Controller, e.Controllers[0])
	}
	e.Framework = stringOr(m.Backend.Framework, e.framework())
	e.Frontend = e.Has(ControllerOpenAPI) && !e.Has(ControllerOpenCLI) && !frontendOff(m.Frontend)
	if m.Frontend != nil && m.Frontend.Auth != nil {
		e.FrontendStore = stringOr(m.Frontend.Auth.Store, DefaultFrontendStore)
	}
	resolveObservability(e, m.Backend.Observability)
	if m.Backend.HTTP != nil && m.Backend.HTTP.Port != 0 {
		e.HTTPPort = m.Backend.HTTP.Port
	}
	resolveAuth(e, m.Backend.Auth)
	e.cors = m.Backend.CORS
	e.Apps = resolveApps(m, e.AuthMode)
	e.Transports = resolveTransports(e.AuthMode, m.Apps)
	return e
}
