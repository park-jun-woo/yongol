package style

// File names.
const (
	FileName    = "style.css"   // the app's sheet specs/<app>/style.css, one self-contained sheet per app
	LegacyFile  = "DESIGN.md"   // legacy design file, no longer read (CSL-001)
	TailwindCSS = "tailwindcss" // the one import of the app's sheet
)

// The diagnostic codes are generated into codes_gen.go from codes.yaml.
// Every parse code is LevelCheck except CodeLegacy: the parser never drops
// input silently, and checks do not run on a set that failed to parse.

// Dark mode strategies (Variant.Strategy).
const (
	DarkMedia = "media"      // no @custom-variant dark: prefers-color-scheme
	DarkClass = "class"      // @custom-variant dark (&:where(.dark, .dark *));
	DarkData  = "data-theme" // @custom-variant dark (&:where([data-theme=dark], [data-theme=dark] *));
)
