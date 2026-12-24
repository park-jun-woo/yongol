package manifest

// Defaults applied by Resolve. This file and the resolve*.go functions are
// the only place a default value of manifest.yaml is decided.
const (
	DefaultLang            = "go"
	DefaultFramework       = "gin"
	DefaultSecretEnv       = "JWT_SECRET"
	DefaultSessionTTL      = "720h"
	DefaultAccessTokenTTL  = "15m"
	DefaultRefreshTokenTTL = "168h"
	DefaultMFAPendingTTL   = "5m"
	DefaultMFASetupTTL     = "10m"
	DefaultMFALockout      = "15m"
	DefaultMFAMaxAttempts  = 5
	DefaultMFABackupCodes  = 10
	DefaultSameSite        = "Lax"
	DefaultFrontendStore   = "localStorage"
	DefaultMetricsPath     = "/metrics"
	DefaultHTTPPort        = 8080
	DefaultFeatures        = "features.yaml" // features catalog when features is unset (no folder detection)

	// Auth transport modes.
	ModeCookie = "cookie"
	ModeBearer = "bearer"
	ModeHybrid = "hybrid"
)
