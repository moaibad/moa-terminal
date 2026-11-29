//go:build windows

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"moa/core/home"
)

func platformApp(paths home.Paths, o application.Options) application.Options {
	o.Windows = application.WindowsOptions{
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
	}
	return o
}

func platformWindow(o application.WebviewWindowOptions) application.WebviewWindowOptions {
	// The UI draws its own title bar (the tab bar): drag area plus
	// minimise / maximise / close. Windows keeps the shadow and the
	// rounded corners of a frameless window.
	o.Frameless = true
	// Acrylic under the page lets the Frosted theme show the desktop
	// blurred; every other theme paints an opaque page over it. Needs
	// Windows 11 22621+; older builds show a plain dark window there.
	o.BackgroundType = application.BackgroundTypeTranslucent
	o.Windows = application.WindowsWindow{BackdropType: application.Acrylic}
	return o
}
