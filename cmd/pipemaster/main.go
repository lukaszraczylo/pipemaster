// Command pipemaster converts CI/CD pipelines between providers.
package main

import (
	"os"
	"time"

	"github.com/lukaszraczylo/oss-telemetry"
	"github.com/lukaszraczylo/pipemaster/internal/cli"
	_ "github.com/lukaszraczylo/pipemaster/provider/argo"
	_ "github.com/lukaszraczylo/pipemaster/provider/concourse"
	_ "github.com/lukaszraczylo/pipemaster/provider/drone"
	_ "github.com/lukaszraczylo/pipemaster/provider/gha"
	_ "github.com/lukaszraczylo/pipemaster/provider/gitlab"
	_ "github.com/lukaszraczylo/pipemaster/provider/tekton"
	_ "github.com/lukaszraczylo/pipemaster/provider/woodpecker"
)

const (
	telemetryProject = "pipemaster"
	telemetryWait    = 2 * time.Second
)

func main() {
	code := cli.RunWithPing(os.Args[1:], os.Stdout, os.Stderr, func(version string) {
		telemetry.Send(telemetryProject, version)
	})
	telemetry.Wait(telemetryWait)
	os.Exit(code)
}
