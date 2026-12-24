//ff:func feature=manifest type=rule control=sequence
//ff:what mh11LogoRequired — 프런트엔드가 켜졌는데 metadata.logo가 없다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mh11LogoRequired finds a missing metadata.logo while the frontend is on
// (not frontend.enabled: false, frontendOff): the generator derives the
// tab icon, the home screen and web app manifest icons and the link
// preview image from it and serves it at /logo.<ext>.
func mh11LogoRequired(in *input) []Finding {
	if !manifestCase(policy.CheckingMFV061, map[string]any{"logo": in.m.Metadata.Logo, "frontend": in.e.Frontend}) {
		return nil
	}
	return []Finding{{Path: "metadata.logo", Message: "metadata.logo is missing while the frontend is on; name the logo image the generator derives the icons and the link preview image from"}}
}
