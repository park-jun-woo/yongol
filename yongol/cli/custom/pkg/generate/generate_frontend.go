//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateFrontend — 프런트엔드가 켜졌으면 STML 사이트가 있는 app마다 react.Generate로 React 앱을, 브랜드 public/ 파일과 함께 arts/frontend/<app>에 쓴다
package generate

import (
	"fmt"
	"maps"

	"github.com/park-jun-woo/stml/react"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// generateFrontend writes, when the manifest turns the frontend on, one
// React app per app that has an STML site and an OpenAPI document
// (frontendApps), in app name order, to <arts>/frontend/<app> (also when
// there is only one app). The stml module's react generator makes the
// files from the site and the input frontendInput builds; every React app
// also gets the same brand files in public/ (brandPublic, from the shared
// specs/brand: the logo, the brand image set and site.webmanifest), made
// once when there is a React app at all.
func generateFrontend(fs *yongol.Fullstack, arts string) error {
	if fs.Manifest == nil || fs.Manifest.Manifest == nil || !manifest.Resolve(fs.Manifest.Manifest).Frontend {
		return nil
	}
	names := frontendApps(fs)
	if len(names) == 0 {
		return nil
	}
	brand, err := brandPublic(fs.SpecsDir, fs.Manifest.Manifest.Metadata)
	if err != nil {
		return err
	}
	for _, name := range names {
		in, err := frontendInput(fs, fs.Apps[name])
		if err != nil {
			return err
		}
		files, err := react.Generate(in)
		if err != nil {
			return fmt.Errorf("frontend %q: %w", name, err)
		}
		maps.Copy(files, brand)
		if err := writeFiles(frontendDir(arts, name), files); err != nil {
			return err
		}
	}
	return nil
}
