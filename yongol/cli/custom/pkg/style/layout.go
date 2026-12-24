//ff:type feature=style type=model
//ff:what Layout — 앱 폴더 기준 시트 위치(앱의 style.css 하나, 훑을 frontend 폴더)
package style

// Layout says where the sheet of one app is, relative to the app folder
// (specs/<app>/) ParseDir reads.
type Layout struct {
	Shared    string   // the app's sheet; "" = FileName ("style.css" in the app folder)
	Frontends []string // frontend directories scanned for unread style.css and DESIGN.md ("frontend" is always scanned)
}
