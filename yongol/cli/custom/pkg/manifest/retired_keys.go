package manifest

// retiredKeys maps the key path of a removed manifest key to the advice
// attached to its unknown-key diagnostic (MFP-003): where the decision
// lives now.
var retiredKeys = map[string]string{
	"frontend.theme":     "frontend.theme was removed: move the colour tokens and radius into the @theme block of the app's style.css (specs/<app>/style.css)",
	"backend.auth.roles": "backend.auth.roles was removed: declare the roles under the manifest root roles: (id and desc); guest, signed and admin are reserved and need no declaration",
	"frontend.design":    "frontend.design was removed: DESIGN.md is replaced by style.css; delete the key and write the sheet at specs/<app>/style.css",
	"frontend.style":     "frontend.style was removed: every app has its own sheet at the fixed place specs/<app>/style.css (there is no shared sheet); delete the key and move the sheet into the app folder",
	"domains":            "domains was removed: the folder is the app. Move each app's OpenAPI, services, frontend, style.css and tests into specs/<app>/ (api/openapi.yaml, services/, frontend/, style.css, tests/) and write its route_prefix, auth_mode, cors and domains (host names) under a root key named after the app (<app>:); the openapi, frontend and style keys are gone",
	"backend.databases":  "backend.databases was removed: a database is a folder specs/dbs/<name>/ (its DDL *.sql directly inside, its queries in models/<featureId>/*.sql); the folder name is the database name and the dialect is postgres",
	"metadata.favicon":   "metadata.favicon was removed: put favicon.ico (16, 32 and 48 px) in the metadata.images folder, or leave it out and the generator derives it from metadata.logo",
	"metadata.og_image":  "metadata.og_image was removed: put og-image.png (1200×630) in the metadata.images folder, or leave it out and the generator derives it from metadata.logo",
}
