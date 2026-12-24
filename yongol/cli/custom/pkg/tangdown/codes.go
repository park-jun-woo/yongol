package tangdown

// ServicesDir is the directory under the specs root that holds the profile
// documents (specs/services/**/*.md; legacy SSaC lived in service/).
const ServicesDir = "services"

// The diagnostic code constants (CodeRead, CodeTangdownCodec, CodeSubjectFile
// …) are generated from codes.yaml into codes_gen.go; YG codes are the
// yongol TANGDOWN profile only. tangdown's own diagnostics keep tangdown's code
// (TGP-NNN, TGV-NNN, TGL-NNN) and message as they are and are not in
// codes.yaml.
