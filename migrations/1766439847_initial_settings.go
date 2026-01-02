// Package migrations/1766439847_initial_settings.go
package migrations

import (
	"os"
	"strconv"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	logsMaxDays, _ := strconv.Atoi(os.Getenv("POCKETBASE_LOGS_MAX_DAYS"))
	logsLogAuthID, _ := strconv.ParseBool(os.Getenv("POCKETBASE_LOGS_LOG_AUTH_ID"))
	logsLogIP, _ := strconv.ParseBool(os.Getenv("POCKETBASE_LOGS_LOG_IP"))

	m.Register(func(app core.App) error {
		settings := app.Settings()

		// for all available settings fields you could check
		// https://github.com/pocketbase/pocketbase/blob/develop/core/settings_model.go#L121-L130
		settings.Meta.AppName = os.Getenv("POCKETBASE_APPNAME")
		settings.Meta.AppURL = os.Getenv("POCKETBASE_APPURL")
		settings.Logs.MaxDays = logsMaxDays
		settings.Logs.LogAuthId = logsLogAuthID
		settings.Logs.LogIP = logsLogIP

		return app.Save(settings)
	}, nil)
}
