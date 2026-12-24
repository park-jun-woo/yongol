//ff:func feature=cli type=util control=sequence
//ff:what tangdownLocale — specs 폴더 manifest.yaml의 backend.tangdown(TANGDOWN 표면 언어). manifest가 없거나 읽히지 않으면 그 진단(MFP-001 등), 키가 없거나 비면 MFV-060 — 언어를 모르면 TANGDOWN를 읽지 않는다
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// tangdownLocale returns the surface language to read the services/ of the
// specs directory in: backend.tangdown of its manifest.yaml, written as is
// (a value other than ko or en is tangdown.Parse's diagnostic). There is no
// default and no manifest is looked for above specs: without a manifest
// that parses the language is "" with the manifest's parse diagnostics
// (MFP-001 when it is missing), and with the key unwritten or empty it is
// "" with the manifest check's MFV-060. The caller reads no TANGDOWN then.
func tangdownLocale(specs string) (string, []diagnostic.Diagnostic) {
	doc, diags := manifest.ParseDir(specs)
	if doc == nil || !diagnostic.Generable(diags) {
		return "", diags
	}
	if locale := doc.Manifest.Backend.Tangdown; locale != "" {
		return locale, nil
	}
	return "", withCode(manifest.Check(doc, manifest.Options{}).Diagnostics, manifest.CodeMFV060)
}
