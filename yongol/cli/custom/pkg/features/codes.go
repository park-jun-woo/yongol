package features

// File names in an app folder specs/<app>/.
const (
	FileName = "features.yaml" // the feature catalog, one per app, unless manifest.yaml features names another file or a folder
	LockName = ".yongol"       // the approval lock, <specs>/<app>/.yongol
)

// manifestName is the one reserved file name: the manifest of a specs
// folder. A features folder must not hold it (FTP-011).
const manifestName = "manifest.yaml"
