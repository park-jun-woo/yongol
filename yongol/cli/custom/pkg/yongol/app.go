//ff:type feature=orchestrator type=model
//ff:what App — app 하나(specs/<app>/)의 SSOT 파싱 결과(features, OpenAPI/OpenCLI/AsyncAPI, STML, TANGDOWN, Hurl, Style)
package yongol

import (
	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// App holds the parse results of the SSOTs of one app folder
// specs/<app>/ (manifest.AppDirs). Cross checks compare the documents of
// one app with each other and with the shared SSOTs (dbs/, internal/,
// manifest.yaml), never with another app's documents.
type App struct {
	// Features is the app's features catalog (<app>/features.yaml, or the
	// manifest features path read relative to the app folder; a folder is
	// merged); nil when absent.
	Features *features.Document

	// OpenAPI is the app's parsed <app>/api/openapi.yaml (kin-openapi model
	// with the source position of every element in its Origin); nil when
	// the app has no OpenAPI file.
	OpenAPI  *openapi.Document
	AsyncAPI *asyncapi.Document // <app>/api/asyncapi.yaml: any when backend.controller declares asyncapi, else that of a ws or wss client; nil otherwise or when absent
	OpenCLI  *opencli.Document  // <app>/api/opencli.yaml when backend.controller declares opencli; nil otherwise or when absent

	// Frontend is the app's parsed STML folder <app>/frontend/, read by the
	// stml module: pages, layouts, the sitemap and the component contracts,
	// every node with its source position; nil when the frontend is off or
	// the app has no frontend.
	Frontend *stml.Site

	// Services holds the app's TANGDOWN documents under <app>/services; nil
	// when the TANGDOWN language is unknown (manifest backend.tangdown), empty
	// when the folder is absent.
	Services *tangdown.Set

	HurlFiles []hurl.File // every .hurl file under <app>/tests in path order
	Style     *style.Set  // the app's sheet <app>/style.css; nil when the frontend is off

	Presences map[SSOTKind]SSOTPresence // presence of the app's SSOT kinds (Features, OpenAPI/OpenCLI, STML, TANGDOWN, Hurl, Style)
}
