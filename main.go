package main

import (
	"embed"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

func main() {
	app := application.New(
		application.Options{
			Name:        "Runik",
			Description: "Generate and manage custom ereader dictionaries for fictional worlds.",
			Icon:        icon,
			Services: []application.Service{
				application.NewService(&AppService{}),
			},
			Linux: application.LinuxOptions{
				ProgramName: "app.runik.runik",
			},
			Assets: application.AssetOptions{
				Handler: application.AssetFileServerFS(assets),
			},
		},
	)

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Runik",
		Width:  1024,
		Height: 768,
		// Based on GNOME design standard https://developer.gnome.org/hig/guidelines/adaptive.html
		MinWidth:         1024,
		MinHeight:        600,
		BackgroundColour: application.RGBA{Red: 27, Green: 38, Blue: 54, Alpha: 1},
		Linux:            application.LinuxWindow{Icon: icon},
	})

	err := app.Run()
	if err != nil {
		println("Error:", err.Error())
	}
}
