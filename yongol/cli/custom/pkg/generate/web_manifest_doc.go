//ff:type feature=generate type=model
//ff:what webManifestDoc — 생성하는 site.webmanifest의 꼴(이름, 아이콘)
package generate

// webManifestDoc is the generated public/site.webmanifest: the app name
// and its icons.
type webManifestDoc struct {
	Name  string            `json:"name"`
	Icons []webManifestIcon `json:"icons"`
}
