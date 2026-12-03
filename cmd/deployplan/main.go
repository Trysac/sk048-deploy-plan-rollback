// Command deployplan generates, validates, and renders progressive deployment plans.
package main

import (
	"os"

	"github.com/Trysac/sk048-deploy-plan-rollback"
)

func main() {
	os.Exit(deployplanrollback.RunCLI(os.Args[1:], os.Stdout, os.Stderr))
}
