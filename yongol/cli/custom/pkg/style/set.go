//ff:type feature=style type=model
//ff:what Set — 앱 하나의 style.css(앱 폴더의 시트 하나)
package style

// Set holds the sheet of one app, at the place Layout says (default
// specs/<app>/style.css). Shared is that sheet: it imports Tailwind and
// declares the tokens, the dark mode variant and the component classes of
// the app. Every app has its own self-contained sheet; no sheet is shared
// between apps.
type Set struct {
	Dir    string // app folder the sheet was read from
	Shared *Sheet // the app's sheet; nil when it is missing or unreadable (CSP-001)
}
