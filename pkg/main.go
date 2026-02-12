package main

import (
	"os"

	"github.com/grafana/grafana-plugin-sdk-go/backend/app"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"

	"github.com/tahopetis/owly/pkg/plugin"
)

func main() {
	if err := app.Manage("tahopetis-owly-app", plugin.NewApp, app.ManageOpts{}); err != nil {
		log.DefaultLogger.Error("Failed to start plugin", "error", err)
		os.Exit(1)
	}
}
