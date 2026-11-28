// moa is the desktop window. It is deliberately thin: it starts (or finds)
// moa_daemon and shows the Svelte UI, which talks to the daemon directly.
package main

import (
	"io/fs"
	"log"
	"log/slog"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"moa/app"
	"moa/core/home"
	"moa/ui"
)

func main() {
	paths := home.Resolve()
	_ = paths.Ensure()
	dev := os.Getenv("MOA_DEV") == "1"
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	assets, err := fs.Sub(ui.Assets, "dist")
	if err != nil {
		log.Fatal(err)
	}
	svc := app.NewService(paths, dev, logger)
	uniqueID := "com.moa.app"
	if dev {
		uniqueID += ".dev"
	}

	var win *application.WebviewWindow
	a := application.New(application.Options{
		Name:        "moa",
		Description: "CLI agent sessions in tabs",
		Services:    []application.Service{application.NewService(svc)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Windows: application.WindowsOptions{
			// Keep WebView2 data inside ~/.moa instead of %APPDATA%.
			WebviewUserDataPath: paths.WebView(),
			// moa shows only its own local page: switch off Edge services it
			// would otherwise start (lighter on RAM and background CPU).
			DisabledFeatures: []string{"msSmartScreenProtection", "msWebOOUI", "msPdfOOUI", "Translate", "AutofillServerCommunication", "OptimizationHints", "MediaRouter"},
			AdditionalBrowserArgs: []string{
				"--disable-background-networking",
				"--disable-component-update",
				"--disable-sync",
				"--disable-extensions",
				"--no-pings",
			},
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: uniqueID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if win != nil {
					win.Restore()
					win.Focus()
				}
			},
		},
	})

	title := "moa"
	if dev {
		title = "moa (dev)"
	}
	win = a.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            title,
		Width:            1280,
		Height:           800,
		MinWidth:         900,
		MinHeight:        560,
		BackgroundColour: application.NewRGB(10, 12, 18), // the default (Glass) theme's ground
		URL:              "/",
		// The UI draws its own title bar (the tab bar): drag area plus
		// minimise / maximise / close. Windows keeps the shadow and the
		// rounded corners of a frameless window.
		Frameless: true,
	})

	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}
