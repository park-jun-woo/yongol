package style

// namespaces are the Tailwind v4 theme variable namespaces
// (tailwindcss.com/docs/theme, "Theme variable namespaces", checked against
// theme.css of tailwindcss 4.3.5), plus text-shadow and default from
// theme.css. A token name is split by the longest namespace it starts
// with: --font-weight-bold is font-weight, not font.
var namespaces = []string{
	"color", "font", "text", "font-weight", "tracking", "leading", "tab-size",
	"breakpoint", "container", "spacing", "radius", "shadow", "inset-shadow",
	"drop-shadow", "text-shadow", "blur", "perspective", "zoom", "aspect",
	"ease", "animate", "default",
}

// bareNamespaces may be declared without a key: --spacing is the base unit
// of every spacing utility, the others are the default of the key-less
// utility (rounded, shadow, blur, ...).
var bareNamespaces = map[string]bool{
	"spacing": true, "radius": true, "shadow": true, "inset-shadow": true,
	"drop-shadow": true, "text-shadow": true, "blur": true,
}

// subProperties are the "--<ns>-<key>--<sub>" companions Tailwind reads,
// per namespace (theme.css: --text-xs--line-height, and the font feature
// and variation settings of --default-font-family).
var subProperties = map[string][]string{
	"text": {"line-height", "letter-spacing", "font-weight"},
	"font": {"font-feature-settings", "font-variation-settings"},
}

// valueKinds is the value form each namespace takes (CSV-003); a missing
// namespace takes any non-empty literal (font stacks, shadows, easings,
// animations).
var valueKinds = map[string]string{
	"color": kindColor, "text": kindLength, "font-weight": kindNumber,
	"tracking": kindLength, "leading": kindLeading, "tab-size": kindInteger,
	"breakpoint": kindLength, "container": kindLength, "spacing": kindLength,
	"radius": kindLength, "blur": kindLength, "perspective": kindLength,
	"zoom": kindZoom, "aspect": kindRatio,
}

// subKinds is the value form of each sub-property.
var subKinds = map[string]string{
	"line-height": kindLeading, "letter-spacing": kindLength, "font-weight": kindNumber,
}

// sizeNames are the T-shirt size keys in increasing order (CSV-006,
// CSL-002). "base" is the text size between sm and lg, so it ranks as md.
var sizeNames = []string{"3xs", "2xs", "xs", "sm", "md", "lg", "xl", "2xl", "3xl", "4xl", "5xl", "6xl", "7xl", "8xl", "9xl"}
