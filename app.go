package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	_ "embed"

	wikibot "github.com/runik-3/builder/wikiBot"
	c "github.com/runik-3/core/core"
	dev "github.com/runik-3/core/device"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed version
var version string

type AppService struct {
	// store app config files
	runikDir string
	// store raw dictionary files
	dictionaryDir string
	// the selected reader device
	device dev.Device
	config c.Config
}

// Startup is called when the app starts. The context is saved so we can call
// the runtime methods
func (a *AppService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	a.checkAppConfigDirExistsIfNotCreate()
	return nil
}

// pull out into config.go
func (a *AppService) checkAppConfigDirExistsIfNotCreate() {
	configDir := c.GetUserConfigDir()

	a.runikDir = filepath.Join(configDir, "runik")
	a.dictionaryDir = filepath.Join(a.runikDir, "dictionaries")

	c.MkdirIfNotExists(a.runikDir)
	c.MkdirIfNotExists(a.dictionaryDir)

	config, err := c.GetOrCreateConfig(a.runikDir)
	if err != nil {
		log.Fatal(err)
	}
	a.config = config
}

func (a *AppService) GetConfig() c.Response[c.Config] {
	config, err := c.GetOrCreateConfig(a.runikDir)
	if err != nil {
		return c.Response[c.Config]{Data: c.Config{}, Error: fmt.Sprintf("There was an error fetching configuration: %s", err.Error())}
	}
	a.config = config
	return c.Response[c.Config]{Data: config, Error: ""}
}

func (a *AppService) SetConfig(config c.Config) c.Response[string] {
	err := c.UpdateConfig(a.runikDir, config)
	if err != nil {
		return c.Response[string]{Data: "", Error: fmt.Sprintf("There was an issue saving configuration: %s", err.Error())}
	}

	// This res has no return value
	return c.Response[string]{Data: "", Error: ""}
}

func (a *AppService) CheckForUpdate() bool {
	return c.UpdateAvailable(version)
}

func (a *AppService) GetVersion() c.Response[string] {
	return c.Response[string]{Data: version, Error: ""}
}

func (a *AppService) SelectDevice() c.Response[dev.Device] {
	deviceDir := a.selectDirectory()

	// Nothing selected
	if deviceDir == "" {
		if a.device != nil {
			// Return existing device selection
			return c.Response[dev.Device]{Data: a.device, Error: ""}
		}
		return c.Response[dev.Device]{Data: dev.Kobo{}, Error: ""}
	}

	device, err := dev.NewDevice(deviceDir, a.runikDir, dev.DeviceOptions{KindlegenPath: a.config.KindlegenPath})
	if err != nil {
		return c.Response[dev.Device]{Data: dev.Kobo{}, Error: err.Error()}
	}
	a.device = device

	return c.Response[dev.Device]{Data: a.device, Error: ""}
}

func (a *AppService) ClearDevice() {
	a.device = nil
}

func (a *AppService) selectDirectory() string {
	app := application.Get()
	dirPath, err := app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		CanChooseFiles:       false,
		CanChooseDirectories: true,
	}).PromptForSingleSelection()

	// Cancelling a dialog on windows throws this error -- let's not fail when
	// users cancel out of a dialog.
	if err != nil && err.Error() != "cancelled by user" {
		// TODO: Also we probably shouldn't be hitting fatal here.
		log.Fatal(err)
	}

	return dirPath
}

func (a *AppService) SelectFile() c.Response[string] {
	app := application.Get()
	filePath, err := app.Dialog.OpenFile().PromptForSingleSelection()

	if err != nil {
		fmt.Errorf("Test %s", err.Error())
		return c.Response[string]{Data: "", Error: "There was an issue selecting the file"}
	}
	return c.Response[string]{Data: filePath, Error: ""}
}

type GeneratorProgress struct {
	Processed int
	Total     int
}

// Sends generator progress to frontend
func (a *AppService) emitProgress(processed int, total int) {
	app := application.Get()
	app.Event.Emit("progressUpdate", GeneratorProgress{Processed: processed, Total: total})
}

func (a *AppService) GetWikiDetails(wikiUrl string) c.Response[wikibot.WikiDetails] {
	details, err := wikibot.GetWikiDetails(wikiUrl)
	if err != nil {
		return c.Response[wikibot.WikiDetails]{Data: wikibot.WikiDetails{}, Error: err.Error()}
	}
	return c.Response[wikibot.WikiDetails]{Data: details, Error: ""}
}
