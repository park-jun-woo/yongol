//ff:type feature=generate type=model
//ff:what webManifestIcon — site.webmanifest의 아이콘 하나(주소, 크기, 형식, 용도)
package generate

// webManifestIcon is one icon of the web app manifest.
type webManifestIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose,omitempty"`
}
