//ff:func feature=generate type=util control=sequence
//ff:what corsFor — manifest backend.cors가 켜졌으면 main의 CORS 값(목록은 Go 식), 아니면 nil
package generate

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// corsFor returns the CORS values of the generated main when the resolved
// manifest turns CORS on (backend.cors.enabled: true), else nil.
func corsFor(m *manifest.Manifest) *corsData {
	if !manifest.Resolve(m).CORS {
		return nil
	}
	c := m.Backend.CORS
	return &corsData{
		AllowOrigins:     fmt.Sprintf("%#v", c.AllowOrigins),
		AllowMethods:     fmt.Sprintf("%#v", c.AllowMethods),
		AllowHeaders:     fmt.Sprintf("%#v", c.AllowHeaders),
		ExposeHeaders:    fmt.Sprintf("%#v", c.ExposeHeaders),
		AllowCredentials: c.AllowCredentials,
		MaxAge:           c.MaxAge,
	}
}
