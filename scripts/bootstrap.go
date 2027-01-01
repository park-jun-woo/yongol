// Generate the first backend without requiring an installed yongl.
package main

import (
	"log"
	"os"

	"github.com/park-jun-woo/yongol/pkg/generate"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: go run bootstrap.go <spec> <new-output-dir>")
	}
	if _, err := os.Lstat(os.Args[2]); !os.IsNotExist(err) {
		log.Fatal("output must be a new directory")
	}
	project := yongol.ParseAll(os.Args[1])
	issues := project.ParseDiagnostics
	for _, app := range project.Apps {
		if app.Services != nil {
			issues = append(issues, tangdown.CheckFuncs(app.Services, project.Custom)...)
		}
	}
	issues = append(issues, generate.Check(project)...)
	if len(issues) != 0 {
		log.Fatal(issues[0].String())
	}
	if err := generate.Generate(project, os.Args[2]); err != nil {
		log.Fatal(err)
	}
}
