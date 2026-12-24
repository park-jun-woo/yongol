package manifest

// The fixed layout of an app folder specs/<app>/ (paths relative to it)
// and the shared folders of the specs folder. The app folder is the app:
// nothing in manifest.yaml names these paths. The app's features catalog
// is <app>/features.yaml too (DefaultFeatures, or the features key read
// relative to the app folder).
const (
	AppOpenAPI     = "api/openapi.yaml"  // the app's OpenAPI document
	AppOpenCLI     = "api/opencli.yaml"  // the app's OpenCLI document
	AppAsyncAPI    = "api/asyncapi.yaml" // the app's AsyncAPI document
	AppServicesDir = "services"          // the app's TANGDOWN documents
	AppFrontendDir = "frontend"          // the app's STML folder (pages, layouts, sitemap, components)
	AppStyle       = "style.css"         // the app's sheet (no shared sheet)
	AppTestsDir    = "tests"             // the app's Hurl files

	SharedDBsDir      = "dbs"      // shared: one folder per database
	SharedInternalDir = "internal" // shared: user Go code (TS functions)
)

// appItems are the entries whose presence makes a direct subfolder of
// the specs folder an app folder (AppDirs), and whose presence at the
// specs root is the retired single-site layout (MFV-068).
var appItems = []string{"api", AppServicesDir, AppFrontendDir, AppStyle, AppTestsDir, DefaultFeatures}
