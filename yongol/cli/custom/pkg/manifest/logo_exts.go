package manifest

// logoExts are the extensions metadata.logo accepts (case ignored): a
// raster the generator decodes and derives the brand images from (PNG,
// WebP), or SVG, which it copies but does not rasterize (MFV-065).
var logoExts = []string{".svg", ".png", ".webp"}
