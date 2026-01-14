package main

import (
	"errors"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/jsvm"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"

	_ "github.com/joaoinez/pewterfelt-pocketbase/migrations"
)

func main() {
	godotenv.Load()

	app := pocketbase.New()

	// loosely check if it was executed using "go run"
	isGoRun := strings.HasPrefix(os.Args[0], os.TempDir())

	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		// enable auto creation of migration files when making collection changes in the Dashboard
		// (the isGoRun check is to enable it only during development)
		Dir:         "migrations",
		Automigrate: isGoRun,
	})

	// enable JavaScript hooks from pb_hooks directory
	jsvm.MustRegister(app, jsvm.Config{
		HooksDir: "pb_hooks",
	})

	// block collection schema changes in production (when not running via "go run")
	if !isGoRun {
		readOnlyError := errors.New("collection schema changes are not allowed in production")

		app.OnCollectionCreate().BindFunc(func(e *core.CollectionEvent) error {
			return readOnlyError
		})

		app.OnCollectionUpdate().BindFunc(func(e *core.CollectionEvent) error {
			return readOnlyError
		})

		app.OnCollectionDelete().BindFunc(func(e *core.CollectionEvent) error {
			return readOnlyError
		})
	}

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		// serves static files from the provided public dir (if exists)
		se.Router.GET("/{path...}", apis.Static(os.DirFS("./pb_public"), false))

		return se.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
