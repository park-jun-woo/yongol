package yongol

// Fixed places of the shared SSOTs under the specs directory
// (pkg/README.md); the app items are at the places of pkg/manifest
// (manifest.AppOpenAPI, AppOpenCLI, AppServicesDir, AppFrontendDir, AppStyle,
// AppTestsDir) inside each app folder.
const (
	manifestFile = "manifest.yaml" // the one reserved name: its directory is the specs directory
	dbsDir       = "dbs"           // dbs/<name>/: one folder per database, the folder name is the database name
	modelsDir    = "models"        // inside a database folder: dbs/<name>/models/<featureId>/*.sql
)
