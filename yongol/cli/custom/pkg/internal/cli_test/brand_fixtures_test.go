package cli_test

import "strings"

// goodBrandManifest is goodManifest (frontend on) with the logo the
// frontend requires (MFV-061); a specs tree with it also holds goodLogo at
// brand/logo.png, read by the brand image rules.
var (
	goodBrandManifest = strings.Replace(goodManifest, "  name: shop\n", "  name: shop\n  logo: brand/logo.png\n", 1)
	goodLogo          = testPNG(512, 512)
)
