package style

import "regexp"

// Value and name patterns.
var (
	hexColor   = regexp.MustCompile(`^#([0-9a-f]{3,4}|[0-9a-f]{6}|[0-9a-f]{8})$`)
	funcColor  = regexp.MustCompile(`^(rgba?|hsla?|hwb|lab|lch|oklab|oklch|color)\([^()]*\)$`)
	lengthRe   = regexp.MustCompile(`^(-?(\d+\.?\d*|\.\d+))(px|rem|em|%|vw|vh|dvh|svh|lvh|ch|ex|lh|cqw|cqh|vmin|vmax)$`)
	numberRe   = regexp.MustCompile(`^-?(\d+\.?\d*|\.\d+)$`)
	integerRe  = regexp.MustCompile(`^\d+$`)
	percentRe  = regexp.MustCompile(`^(\d+\.?\d*|\.\d+)%$`)
	ratioRe    = regexp.MustCompile(`^(\d+\.?\d*|\.\d+) ?/ ?(\d+\.?\d*|\.\d+)$`)
	kebabRe    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	ansiRe     = regexp.MustCompile("\x1b\\[[0-9;]*m")
	cliUtility = regexp.MustCompile("Cannot apply (?:unknown )?utility class `([^`]*)`")
)
